package acceptance

import (
	"os"
	"path/filepath"
	"testing"
	"wasd/internal/config"
)

func TestPreferencesCannotRestoreExecutionOrOverrideHardware(t *testing.T) {
	// A hand-edited/stale preference file must not introduce executable state or
	// authoritative mount limits. This is a startup-safety boundary, not a JSON
	// round-trip test mirroring the Config struct.
	for _, field := range []string{"armed", "manual_allowed", "lease_token", "pressed", "max_rate_mhz", "acceleration_mhz_per_s", "tracking_intent"} {
		t.Run(field, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "preferences.json")
			if err := os.WriteFile(p, []byte(`{"`+field+`":true}`), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := config.Load(p); err == nil {
				t.Fatalf("accepted executable/hardware preference %s", field)
			}
		})
	}
}

func TestShippedPreferencesExampleLoadsThroughActualConfigParser(t *testing.T) {
	if _, err := config.Load("../../docs/config.example.json"); err != nil {
		t.Fatalf("shipped preferences failed actual Config.Load: %v", err)
	}
}
