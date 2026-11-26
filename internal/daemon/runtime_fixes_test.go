package daemon

import (
	"testing"

	"github.com/lsy223622/UniDERP/v2/internal/config"
)

func TestNodeControllerURLForUnboundMember(t *testing.T) {
	cfg := config.Config{
		Mode:       config.ModeMember,
		Controller: &config.ControllerConfig{Enabled: false},
		Server:     config.ServerConfig{Hostname: "relay.example.com"},
	}
	if got := nodeControllerURL(cfg); got != "" {
		t.Fatalf("expected empty controller URL for unbound member, got %q", got)
	}
}
