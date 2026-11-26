package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotFoundDoesNotInvokeProvider(t *testing.T) {
	calls := 0
	srv := NewServer(func() Snapshot {
		calls++
		return Snapshot{Live: true, Ready: true, Startup: true}
	})
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	srv.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("got %d want 404", w.Code)
	}
	if calls != 0 {
		t.Fatalf("expected 0 provider calls on 404, got %d", calls)
	}
}
