package acceptance

import (
	pb "mount-service/gen/mount/v1"
	"strings"
	"testing"
	"time"
	"wasd/internal/client"
)

func TestExplicitOperatorButtonsDoNotRequirePadFocus(t *testing.T) {
	f := setup(t)
	if len(f.m.audit()) != 0 {
		t.Fatal("startup sent a mutation")
	}
	f.c.SetFocused(false)
	f.c.Arm()
	f.until("explicit unfocused ARM admitted", func() bool {
		return f.m.count(pb.Action_ARM, pb.Axis_AXIS_UNSPECIFIED) == 1 && f.c.Snapshot().Service.Armed
	})
	f.c.SetTracking(true)
	f.until("explicit unfocused tracking admitted", func() bool {
		return f.m.count(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED) == 1 && f.c.Snapshot().Service.Tracking.GetIntent()
	})
	time.Sleep(80 * time.Millisecond)
	if f.m.count(pb.Action_ARM, pb.Axis_AXIS_UNSPECIFIED) != 1 || f.m.count(pb.Action_START_TRACKING, pb.Axis_AXIS_UNSPECIFIED) != 1 {
		t.Fatal("explicit button mutation duplicated")
	}
	if f.c.Snapshot().ManualAllowed {
		t.Fatal("operator button auto-enabled manual keyboard control")
	}
}

func TestEstopFaultBlocksArmWithoutAutomaticFaultClear(t *testing.T) {
	f := setup(t)
	f.m.mu.Lock()
	f.m.fault = "ESTOP"
	f.m.mu.Unlock()
	f.until("fresh ESTOP visible", func() bool { return f.c.Snapshot().Service.Fault == "ESTOP" })
	f.c.SetFocused(false)
	f.c.Arm()
	f.until("operator receives ESTOP reason", func() bool { return strings.Contains(f.c.Snapshot().Reason, "ESTOP") })
	time.Sleep(80 * time.Millisecond)
	if len(f.m.audit()) != 0 {
		t.Fatalf("ESTOP state sent ARM/clear/other mutations: %v", f.m.audit())
	}
}

func TestPendingExplicitArmStillRevokedByStopGeneration(t *testing.T) {
	b := &preparedBarrier{action: pb.Action_ARM, entered: make(chan struct{}), gate: make(chan struct{})}
	f := setupWith(t, nil, func(tr client.Transport) client.Transport { b.Transport = tr; return b })
	defer func() {
		select {
		case <-b.gate:
		default:
			close(b.gate)
		}
	}()
	f.c.SetFocused(false)
	f.c.Arm()
	select {
	case <-b.entered:
	case <-time.After(time.Second):
		t.Fatal("explicit ARM preparation never entered")
	}
	f.c.Stop()
	f.until("STOP dispatched", func() bool { return f.m.count(pb.Action_STOP_MOUNT, pb.Axis_AXIS_UNSPECIFIED) > 0 })
	close(b.gate)
	time.Sleep(100 * time.Millisecond)
	if f.m.count(pb.Action_ARM, pb.Axis_AXIS_UNSPECIFIED) != 0 {
		t.Fatal("revoked prepared ARM executed after STOP")
	}
}
