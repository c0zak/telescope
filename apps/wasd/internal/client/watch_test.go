package client

import (
	pb "mount-service/gen/mount/v1"
	"testing"
)

func TestStreamSafetyTransitionBeforeCoalescing(t *testing.T) {
	healthy := &pb.StatusResponse{LinkState: "READY", Linked: true, Armed: true, Session: 1, Axes: []*pb.AxisState{{Axis: pb.Axis_RA, Enabled: true}, {Axis: pb.Axis_DEC}}}
	initial := &pb.StatusResponse{LinkState: "READY", Linked: true, Session: 1, Axes: []*pb.AxisState{{Axis: pb.Axis_RA}, {Axis: pb.Axis_DEC}}}
	if unsafeTransition(nil, initial) || unsafeTransition(initial, healthy) || unsafeTransition(healthy, healthy) {
		t.Fatal("ordinary startup or stable samples treated as safety loss")
	}
	for name, bad := range map[string]*pb.StatusResponse{
		"disarm":       initial,
		"session":      {LinkState: "READY", Linked: true, Armed: true, Session: 2},
		"fault":        {LinkState: "READY", Linked: true, Fault: "ESTOP"},
		"disconnect":   {LinkState: "DISCONNECTED"},
		"axis-disable": {LinkState: "READY", Linked: true, Armed: true, Session: 1, Axes: []*pb.AxisState{{Axis: pb.Axis_RA}, {Axis: pb.Axis_DEC}}},
		"axis-stale":   {LinkState: "READY", Linked: true, Armed: true, Session: 1, Axes: []*pb.AxisState{{Axis: pb.Axis_RA, Enabled: true, Stale: true}, {Axis: pb.Axis_DEC}}},
	} {
		t.Run(name, func(t *testing.T) {
			if !unsafeTransition(healthy, bad) {
				t.Fatal("unsafe sample not latched before latest replacement")
			}
		})
	}
}
