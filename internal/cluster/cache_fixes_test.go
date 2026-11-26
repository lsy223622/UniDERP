package cluster

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPeekCacheDoesNotAdvanceWatermark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policy.json")
	now := time.Now().UTC().Truncate(time.Second)
	p := Policy{
		ClusterID:   "cluster-1",
		NodeID:      "node-1",
		Revision:    1,
		GeneratedAt: now,
		Grants:      []GrantPolicy{},
		QoS:         QoSPolicy{BudgetBPS: 1000, OwnerWeight: 8, SharedWeight: 2, Tailnets: []TailnetQoS{}},
	}
	if err := SaveCache(path, p); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path + ".watermark")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := PeekCache(path, "cluster-1", "node-1", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Revision != 1 {
		t.Fatalf("unexpected revision %d", loaded.Revision)
	}
	after, err := os.ReadFile(path + ".watermark")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("PeekCache modified watermark file")
	}
}
