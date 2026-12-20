package control

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lsy223622/UniDERP/v2/internal/cluster"
	"tailscale.com/types/key"
)

func TestLoginCSRFAndIPv6RateLimit(t *testing.T) {
	_, h, _, _ := accountTestServer(t)

	for _, tc := range []struct {
		name   string
		ct     string
		origin string
		sfs    string
	}{
		{"text_plain_ct", "text/plain", "", ""},
		{"cross_origin", "application/json", "https://evil.example.com", ""},
		{"cross_site_fetch", "application/json", "", "cross-site"},
	} {
		r := httptest.NewRequest("POST", "https://control.example.com/api/v1/login", strings.NewReader(`{"username":"admin","password":"wrong"}`))
		if tc.ct != "" {
			r.Header.Set("Content-Type", tc.ct)
		}
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if tc.sfs != "" {
			r.Header.Set("Sec-Fetch-Site", tc.sfs)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s: got %d want 403", tc.name, w.Code)
		}
	}

	// IPv6 addresses within the same /64 share a rate-limit bucket.
	for i := 1; i <= 6; i++ {
		r := httptest.NewRequest("POST", "https://control.example.com/api/v1/login", strings.NewReader(`{"username":"admin","password":"wrong"}`))
		r.RemoteAddr = "[2001:db8:1:2::" + strconv.Itoa(i) + "]:1234"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := http.StatusUnauthorized
		if i == 6 {
			want = http.StatusTooManyRequests
		}
		if w.Code != want {
			t.Fatalf("ipv6 attempt %d: got %d want %d", i, w.Code, want)
		}
	}
}

func TestLoginRateLimitEvictsOldestAttempt(t *testing.T) {
	s, _, _, _ := accountTestServer(t)
	h := newHTTPHandler(s)
	// Seed the full window so bcrypt runtime cannot expire earlier attempts.
	until := time.Now().Add(time.Minute)
	for i := range 1024 {
		ip := "10." + strconv.Itoa(i/256) + "." + strconv.Itoa(i%256) + ".1"
		h.attempts[ip] = loginAttempt{count: 1, until: until.Add(time.Duration(i) * time.Millisecond)}
	}
	r := httptest.NewRequest("POST", "https://control.example.com/api/v1/login", strings.NewReader(`{"username":"admin","password":"wrong"}`))
	r.RemoteAddr = "10.4.0.1:1234"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("new IP: got %d want 401", w.Code)
	}
	if _, ok := h.attempts["10.0.0.1"]; ok {
		t.Fatal("oldest attempt was not evicted")
	}
	if len(h.attempts) != 1024 || h.attempts["10.4.0.1"].count != 1 {
		t.Fatal("expected new IP in a full rate-limit window")
	}
}

func TestSessionChallengeEvictsOldestInsteadOfLockout(t *testing.T) {
	s, _, _, n, _, _ := registeredTestNode(t)
	for i := 0; i < 12; i++ {
		if _, err := s.SessionChallenge(t.Context(), n.ID, "original"); err != nil {
			t.Fatalf("challenge %d failed: %v", i, err)
		}
	}
}

func TestDomainVerifierRejectsNAT64AndSpecialPrefixes(t *testing.T) {
	v := newDomainVerifier([]netip.Prefix{netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("240.0.0.0/4")})
	for _, raw := range []string{
		"64:ff9b::169.254.169.254",
		"64:ff9b::127.0.0.1",
		"240.0.0.1",
	} {
		if v.allowed(netip.MustParseAddr(raw)) {
			t.Fatalf("expected %s to be rejected", raw)
		}
	}
	vStrict := newDomainVerifier(nil)
	for _, raw := range []string{"64:ff9b:1::1", "100::1", "2001::1", "2002::1"} {
		if vStrict.allowed(netip.MustParseAddr(raw)) {
			t.Fatalf("expected %s to be rejected without allowlist", raw)
		}
	}
}

func TestExpiredGrantExcludedFromStatusQoSAndPolicy(t *testing.T) {
	s, _, member, n, _, _ := registeredTestNode(t)
	now := time.Now().UTC().Truncate(time.Second)
	s.now = func() time.Time { return now }
	policyTailnet(t, s, member.ID, "shared", []identityKey{{NodePublic: key.NewNode().Public().String()}}, now)
	if _, err := s.db.Exec(`INSERT INTO grants(id,node_id,tailnet_id,state,revision,explicit_until,last_control_success) VALUES(?,?,?,'active',1,?,?)`,
		randomToken(), n.ID, "shared", now.Add(-10*time.Second).Unix(), now.Unix()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NodeStatus(t.Context(), member, n.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("NodeStatus with expired grant: got %v want ErrForbidden", err)
	}
	if _, err := s.NodeQoS(t.Context(), member, n.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("NodeQoS with expired grant: got %v want ErrForbidden", err)
	}
	p, err := s.BuildPolicy(t.Context(), n.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Grants) != 0 {
		t.Fatalf("expected 0 grants in policy for expired grant, got %d", len(p.Grants))
	}
}

func TestSaveNodeReportToleratesDeletedTailnetOnOlderRevision(t *testing.T) {
	s, _, member, n, _, session := registeredTestNode(t)
	now := time.Now().UTC().Truncate(time.Second).Add(2 * time.Second)
	s.now = func() time.Time { return now }
	policyTailnet(t, s, member.ID, "shared", []identityKey{{NodePublic: key.NewNode().Public().String()}}, now)
	policyGrant(t, s, n.ID, "shared", "active", now)
	if _, err := s.BuildPolicy(t.Context(), n.ID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DELETE FROM tailnets WHERE id='shared'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BuildPolicy(t.Context(), n.ID, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	report := cluster.NodeReport{
		Revision:   1,
		ObservedAt: now,
		Traffic:    []cluster.TailnetTraffic{{TailnetID: "shared", RXPayloadBytes: 100, TXPayloadBytes: 200}},
	}
	if _, err := s.NodeHeartbeat(t.Context(), session.Token, &report); err != nil {
		t.Fatalf("NodeHeartbeat failed on deleted tailnet report from older revision: %v", err)
	}
}

func TestProbeNodePersistsFailedProbesInsteadOf500(t *testing.T) {
	s, admin, _, n, _, _ := registeredTestNode(t)
	s.probeDomain = func(ctx context.Context, domain string, derpPort, stunPort int) NodeProbes {
		return NodeProbes{
			DERP: Probe{State: "failed", ObservedAt: time.Now().UTC()},
			STUN: Probe{State: "failed", ObservedAt: time.Now().UTC()},
		}
	}
	probes, err := s.ProbeNode(t.Context(), admin, n.ID)
	if err != nil {
		t.Fatalf("ProbeNode returned error: %v", err)
	}
	if probes.DERP.State != "failed" || probes.STUN.State != "failed" {
		t.Fatalf("unexpected probe states: %+v", probes)
	}
}

func TestFinishModeSwitchExpiresOfflineNodesWithoutGet(t *testing.T) {
	s, admin, _, n, _, _ := registeredTestNode(t)
	now := time.Now().UTC().Truncate(time.Second)
	s.now = func() time.Time { return now }
	raw, err := json.Marshal(ModeSwitchStatus{
		ID:       "switch-1",
		Target:   "standalone",
		Stage:    "revoking",
		Revision: 1,
		Nodes: []NodeRevocationProgress{{
			NodeID:         n.ID,
			Domain:         n.Domain,
			State:          "waiting",
			ExpiryKnown:    true,
			EffectiveUntil: now.Add(10 * time.Second),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO mode_operations(id,active,state_json) VALUES('switch-1',1,?)", string(raw)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT OR REPLACE INTO settings(key,value) VALUES('mode_switch_id','switch-1')"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(20 * time.Second)
	if err := s.FinishModeSwitch(t.Context(), admin, "switch-1"); err != nil {
		t.Fatalf("FinishModeSwitch failed without GET: %v", err)
	}
}
