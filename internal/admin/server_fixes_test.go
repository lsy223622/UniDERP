package admin

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCloseDoesNotRemoveExistingNonSocketFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("version: 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(path, func(context.Context, Request) Response { return Response{OK: true} })
	if err := srv.Start(); err == nil {
		t.Fatal("expected Start to reject regular file")
	}
	if err := srv.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected existing file to remain intact: %v", err)
	}
}
