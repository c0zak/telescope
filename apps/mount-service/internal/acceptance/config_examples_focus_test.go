package acceptance_test

import (
	"mount-service/internal/config"
	"testing"
)

func TestFocusDocumentedMountExamplesLoadWithoutInventedCalibration(t *testing.T) {
	for _, name := range []string{"config.simulated.json", "config.hardware.example.json"} {
		t.Run(name, func(t *testing.T) {
			c, err := config.Load("../../docs/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if c.Focus.MaxRate != 200000 || c.Focus.Acceleration != 200000 || c.Focus.HoldMode != "AUTO_OFF" || c.Focus.AutoOffDelayMS != 500 || c.Focus.SettleMS != 20 || c.Focus.MaxFiniteSteps != 20 || c.Focus.StepsPerDegree != 0 || c.Focus.LimitsEnabled {
				t.Fatalf("example invented calibration or changed conservative Focus policy: %+v", c.Focus)
			}
			if name == "config.hardware.example.json" && (c.Simulate || c.Port != "" || c.ConfirmedFirmware) {
				t.Fatal("hardware example should remain unconfigured/unconfirmed; no device is opened by this parser test")
			}
		})
	}
}
