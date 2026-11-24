package control

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"tailscale.com/net/stun"
)

type Probe struct {
	State      string    `json:"state"`
	ObservedAt time.Time `json:"observed_at"`
}

type NodeProbes struct {
	DERP Probe `json:"derp"`
	STUN Probe `json:"stun"`
}

func (v *domainVerifier) probe(ctx context.Context, domain string, derpPort, stunPort int) NodeProbes {
	result := NodeProbes{}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		derpCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		err := v.probeDERP(derpCtx, domain, derpPort)
		result.DERP = Probe{State: "failed", ObservedAt: time.Now().UTC()}
		if err == nil {
			result.DERP.State = "ok"
		}
	}()
	go func() {
		defer wg.Done()
		stunCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		err := v.probeSTUN(stunCtx, domain, stunPort)
		result.STUN = Probe{State: "failed", ObservedAt: time.Now().UTC()}
		if err == nil {
			result.STUN.State = "ok"
		}
	}()
	wg.Wait()
	return result
}

func (v *domainVerifier) probeDERP(ctx context.Context, domain string, port int) error {
	expectedPort := strconv.Itoa(port)
	transport := &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return v.dialDomainPort(ctx, network, address, expectedPort)
	}, TLSClientConfig: &tls.Config{RootCAs: v.tlsRoots}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := http.NewRequestWithContext(ctx, "GET", "https://"+net.JoinHostPort(domain, expectedPort)+"/derp/probe", nil)
	if err != nil {
		return err
	}
	response, err := client.Do(r)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("DERP probe failed")
	}
	return nil
}

func (v *domainVerifier) probeSTUN(ctx context.Context, domain string, port int) error {
	expectedPort := strconv.Itoa(port)
	ips, err := v.resolve(ctx, domain)
	if err != nil {
		return err
	}
	for i, ip := range ips {
		attemptCtx, cancel := perIPContext(ctx, len(ips)-i)
		conn, err := v.dial(attemptCtx, "udp", net.JoinHostPort(ip.String(), expectedPort))
		if err != nil {
			cancel()
			continue
		}
		host, remotePort, splitErr := net.SplitHostPort(conn.RemoteAddr().String())
		remote, parseErr := netip.ParseAddr(host)
		if splitErr != nil || parseErr != nil || remote.Unmap() != ip.Unmap() || remotePort != expectedPort || !v.allowed(remote) {
			cancel()
			conn.Close()
			return errors.New("STUN target changed")
		}
		stop := context.AfterFunc(attemptCtx, func() { conn.Close() })
		deadline, _ := attemptCtx.Deadline()
		err = conn.SetDeadline(deadline)
		id := stun.NewTxID()
		if err == nil {
			_, err = conn.Write(stun.Request(id))
		}
		if err == nil {
			buffer := make([]byte, 1500)
			n, readErr := conn.Read(buffer)
			err = readErr
			if err == nil {
				got, _, parseErr := stun.ParseResponse(buffer[:n])
				err = parseErr
				if err == nil && got != id {
					err = errors.New("STUN transaction changed")
				}
			}
		}
		stop()
		cancel()
		conn.Close()
		if err == nil {
			return nil
		}
	}
	return errors.New("STUN probe failed")
}

func (s *Store) ProbeNode(ctx context.Context, actor Actor, id string) (NodeProbes, error) {
	if s.probeDomain == nil || s.nodeRequests == nil {
		return NodeProbes{}, ErrInvalid
	}
	n, err := s.Node(ctx, actor, id)
	if err != nil {
		return NodeProbes{}, err
	}
	if n.State != "registered" && n.State != "ready" && n.State != "offline" {
		return NodeProbes{}, ErrConflict
	}
	select {
	case s.nodeRequests <- struct{}{}:
		defer func() { <-s.nodeRequests }()
	default:
		return NodeProbes{}, ErrRateLimited
	}
	probeCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	result := s.probeDomain(probeCtx, n.Domain, n.DERPPort, n.STUNPort)
	cancel()
	if ctx.Err() != nil {
		return NodeProbes{}, ctx.Err()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return NodeProbes{}, err
	}
	defer tx.Rollback()
	if err := activeActor(ctx, tx, actor); err != nil {
		return NodeProbes{}, err
	}
	var domain, owner, state string
	var derpPort, stunPort int
	if err := tx.QueryRowContext(ctx, "SELECT domain,owner_id,state,derp_port,stun_port FROM nodes WHERE id=?", id).Scan(&domain, &owner, &state, &derpPort, &stunPort); err != nil {
		return NodeProbes{}, err
	}
	if err := RequireOwner(actor, owner); err != nil {
		return NodeProbes{}, err
	}
	if domain != n.Domain || derpPort != n.DERPPort || stunPort != n.STUNPort || (state != "registered" && state != "ready" && state != "offline") {
		return NodeProbes{}, ErrConflict
	}
	body, err := json.Marshal(result)
	if err != nil {
		return NodeProbes{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO node_observations(node_id,probes_json) VALUES(?,?) ON CONFLICT(node_id) DO UPDATE SET probes_json=excluded.probes_json", id, body); err != nil {
		return NodeProbes{}, err
	}
	if err := writeAudit(ctx, tx, actor.ID, owner, "node", id, "node.probe"); err != nil {
		return NodeProbes{}, err
	}
	return result, tx.Commit()
}
