package serial

import (
	"context"
	"mount-service/internal/device"
	"testing"
	"time"
)

func TestUnsolicitedTelemetryDoesNotOccupyRequestWindow(t *testing.T) {
	a := NewSimulator().(*Adapter)
	a.cfg.PollInterval = time.Hour
	if e := a.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	initial := a.Snapshot().System.ReceivedAt
	sendOK(t, a, device.Command{Kind: device.SetTelemetry, Value: 250})
	until := time.Now().Add(600 * time.Millisecond)
	for time.Now().Before(until) {
		sendOK(t, a, device.Command{Kind: device.Info})
		time.Sleep(10 * time.Millisecond)
	}
	s := a.Snapshot()
	if !s.System.ReceivedAt.After(initial) || s.State != device.Ready || s.System.Armed {
		t.Fatalf("unsolicited status not routed %+v", s)
	}
}
