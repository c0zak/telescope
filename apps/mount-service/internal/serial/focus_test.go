package serial

import (
	"context"
	"errors"
	"mount-service/internal/device"
	"strings"
	"testing"
	"time"
)

func focusRead(t *testing.T, a device.Adapter) device.AxisStatus {
	t.Helper()
	sendOK(t, a, device.Command{Kind: device.AxisStatusQuery, Axis: device.FOCUS})
	return a.Snapshot().Axes[device.FOCUS]
}
func TestFocusProfilesAndConditionalReference(t *testing.T) {
	old := NewLegacySimulator()
	if err := old.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	if old.Snapshot().Identity.Firmware != "1.0.0" || old.Snapshot().Identity.Capabilities["focus"] {
		t.Fatal("legacy profile")
	}
	_, err := old.Send(context.Background(), device.Command{Kind: device.Rate, Axis: device.FOCUS, Rate: 1000})
	var reject *device.RejectedError
	if !errors.As(err, &reject) || reject.Code != "UNSUPPORTED" {
		t.Fatalf("legacy focus %v", err)
	}
	a := NewSimulator()
	if err := a.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	f := a.Snapshot().Axes[device.FOCUS]
	if f.MaxFiniteSteps != 20 || f.AutoOffDelayMS != 500 || f.SettleMS != 20 || f.HoldMode != "AUTO_OFF" || f.Energized || f.PositionReferenced {
		t.Fatalf("defaults %+v", f)
	}
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.FOCUS})
	if f = focusRead(t, a); f.Energized {
		t.Fatal("ENABLE energized")
	}
	for _, c := range []device.Command{{Kind: device.Move, Axis: device.FOCUS, Delta: 21, Rate: 100000}, {Kind: device.MoveTo, Axis: device.FOCUS, Position: 0, Rate: 100000}} {
		if _, err := a.Send(context.Background(), c); !errors.As(err, &reject) {
			t.Fatalf("accepted %+v %v", c, err)
		}
	}
	sendOK(t, a, device.Command{Kind: device.Zero, Axis: device.FOCUS, Position: 123})
	if f = focusRead(t, a); !f.PositionReferenced || f.Position != 123 || f.Energized {
		t.Fatalf("zero %+v", f)
	}
	sendOK(t, a, device.Command{Kind: device.ClearFocusReference, Axis: device.FOCUS})
	if f = focusRead(t, a); f.PositionReferenced || f.Position != 123 {
		t.Fatalf("clear %+v", f)
	}
	if _, err := a.Send(context.Background(), device.Command{Kind: device.Pulse, Axis: device.FOCUS, Rate: 1, DurationMS: 1}); !errors.As(err, &reject) {
		t.Fatalf("FOCUS pulse %v", err)
	}
}
func TestFocusFiniteLifecycleAutoOffAndIndependentStop(t *testing.T) {
	a := NewSimulator()
	if e := a.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	sendOK(t, a, device.Command{Kind: device.Arm})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.FOCUS})
	sendOK(t, a, device.Command{Kind: device.Enable, Axis: device.RA})
	sendOK(t, a, device.Command{Kind: device.Rate, Axis: device.RA, Rate: 139046})
	admission, err := a.Send(context.Background(), device.Command{Kind: device.Move, Axis: device.FOCUS, Delta: 10, Rate: 100000})
	if err != nil || !admission.Running {
		t.Fatalf("admission %+v %v", admission, err)
	}
	f := focusRead(t, a)
	if !f.Energized || f.Ready || f.Position != 0 {
		t.Fatalf("initial settle %+v", f)
	}
	deadline := time.After(2 * time.Second)
	for {
		select {
		case e := <-a.Events():
			if e.Session == admission.Session && e.Request == admission.Request && e.Kind == device.EventDone {
				goto done
			}
		case <-deadline:
			t.Fatal("missing finite DONE")
		}
	}
done:
	f = focusRead(t, a)
	if f.Position != 10 || f.Phase != 2 || f.Mode != "IDLE" || !f.Energized {
		t.Fatalf("finite %+v", f)
	}
	time.Sleep(550 * time.Millisecond)
	f = focusRead(t, a)
	if f.Energized || !f.Enabled || f.Position != 10 {
		t.Fatalf("autooff %+v", f)
	}
	sendOK(t, a, device.Command{Kind: device.Stop, Scope: device.ScopeMount})
	if f = focusRead(t, a); f.Energized || f.Position != 10 {
		t.Fatalf("mount stop %+v", f)
	}
	sendOK(t, a, device.Command{Kind: device.Move, Axis: device.FOCUS, Delta: -1, Rate: 20000})
	f = focusRead(t, a)
	if f.Ready || f.Position != 10 {
		t.Fatalf("restore counted %+v", f)
	}
	sendOK(t, a, device.Command{Kind: device.Stop, Scope: device.ScopeAxis, Axis: device.FOCUS})
	if f = focusRead(t, a); f.Mode != "IDLE" {
		t.Fatal(f)
	}
}
func TestFocusStrictProfileAndStatusBound(t *testing.T) {
	a := &Adapter{profile: "1.1.0"}
	p := &attempt{body: "CAPS", acked: true}
	f, _ := parseFrame("DONE 1 1 CAPS axes=RA,DEC rate=1 move=1 move_to=1 pulse=1 ramp=1 stop=1 estop=1 focus=0 heaters=0 eeprom=0 hw_wdt=0 window=1")
	if a.validateTerminal(p, f, false) == nil {
		t.Fatal("accepted mismatched legacy CAPS for1.1")
	}
	line := "STATUS 4294967295 4294967295 FOCUS en=1 mode=MOVE pos=-9223372036854775808 base=-1597444 rate=-1597444 target=9223372036854775807 left=18446744073709551615 max=1597444 acc=2000000 limits=1 energized=1 phase=7 ref=1 ready=1"
	f, e := parseFrame(line)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = axisFrom(f); e != nil {
		t.Fatal(e)
	}
	f.fields["phase"] = "8"
	if _, e = axisFrom(f); e == nil {
		t.Fatal("accepted phase8")
	}
	f.fields["phase"] = "7"
	f.fields["energized"] = "0"
	if _, e = axisFrom(f); e == nil {
		t.Fatal("ready unenergized")
	}
	if _, e := parseFrame(strings.Replace(bootMarkerFocus, "1.1.0", "9.9.9", 1)); e == nil {
		t.Fatal("accepted unknownBOOT")
	}
}

func TestLegacyRejectsUnadvertisedFocusTelemetry(t *testing.T) {
	a := &Adapter{profile: "1.0.0"}
	if e := a.apply(&attempt{}, frame{kind: "STATUS", tag: "FOCUS"}); e == nil {
		t.Fatal("legacy profile accepted FOCUS telemetry")
	}
}
