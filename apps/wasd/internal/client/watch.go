package client

import (
	"context"
	"io"
	"sync"
	"time"

	pb "mount-service/gen/mount/v1"
)

// Notice coalesces stream updates. Invalidations survive replacement by a newer
// ordinary sample, so a slow UI/controller cannot hide a gap or disconnect.
type Notice struct {
	Sequence     uint64
	Epoch        string
	Invalid      bool
	FocusInvalid bool
	Reason       string
	Status       *pb.StatusResponse
}
type Watcher interface {
	Watch(context.Context) <-chan Notice
}

func (c *Client) Watch(ctx context.Context) <-chan Notice {
	out := make(chan Notice, 1)
	var mu sync.Mutex
	push := func(n Notice) {
		mu.Lock()
		defer mu.Unlock()
		select {
		case old := <-out:
			n.FocusInvalid = n.FocusInvalid || old.FocusInvalid
			if old.Invalid {
				n.Invalid = true
				if n.Reason == "" {
					n.Reason = old.Reason
				}
			}
		default:
		}
		select {
		case out <- n:
		default:
		}
	}
	var wg sync.WaitGroup
	for _, telemetry := range []bool{true, false} {
		wg.Add(1)
		go func(telemetry bool) {
			defer wg.Done()
			var epoch string
			var seq uint64
			var previous *pb.StatusResponse
			connectedBefore := false
			for ctx.Err() == nil {
				var recv func() (*pb.Event, error)
				var err error
				if telemetry {
					var s pb.Mount_SubscribeTelemetryClient
					s, err = c.rpc.SubscribeTelemetry(ctx, &pb.SubscribeRequest{})
					if err == nil {
						recv = s.Recv
					}
				} else {
					var s pb.Mount_SubscribeEventsClient
					s, err = c.rpc.SubscribeEvents(ctx, &pb.SubscribeRequest{})
					if err == nil {
						recv = s.Recv
					}
				}
				first := true
				for err == nil && ctx.Err() == nil {
					var e *pb.Event
					e, err = recv()
					if err != nil {
						break
					}
					if e == nil {
						err = io.ErrUnexpectedEOF
						break
					}
					invalid := e.ServiceInstanceId == "" || epoch != "" && epoch != e.ServiceInstanceId
					reason := ""
					if invalid {
						reason = "Экземпляр сервиса в подписке изменился"
					}
					if first && connectedBefore {
						invalid = true
						reason = "Подписка восстановлена: требуется повторная синхронизация"
					}
					if !first && e.Kind != "SNAPSHOT" && e.Sequence > seq+1 {
						invalid = true
						reason = "Пропуск последовательности подписки"
					}
					if !first && e.Kind != "SNAPSHOT" && e.Sequence <= seq && epoch == e.ServiceInstanceId {
						continue
					}
					focusInvalid := focusUnsafe(previous, e.Status)
					if unsafeTransition(previous, e.Status) {
						invalid = true
						reason = "Небезопасное состояние в подписке"
					}
					if e.Status != nil {
						previous = e.Status
					}
					epoch = e.ServiceInstanceId
					seq = e.Sequence
					first = false
					connectedBefore = true
					push(Notice{Sequence: e.Sequence, Epoch: epoch, Invalid: invalid, FocusInvalid: focusInvalid, Reason: reason, Status: e.Status})
				}
				if ctx.Err() != nil {
					return
				}
				push(Notice{Epoch: epoch, Invalid: true, Reason: "Подписка Mount Service потеряна"})
				select {
				case <-ctx.Done():
					return
				case <-time.After(250 * time.Millisecond):
				}
			}
		}(telemetry)
	}
	go func() { wg.Wait(); close(out) }()
	return out
}

// Compute sticky safety transitions before the bounded latest slot can replace
// a sample. An initial disarmed/disabled snapshot is normal, not a transition.
func unsafeTransition(old, now *pb.StatusResponse) bool {
	if now == nil {
		return false
	}
	if now.Stale || now.LinkState != "READY" || !now.Linked || now.Fault != "" && now.Fault != "NONE" {
		return true
	}
	for _, a := range now.Axes {
		if a.Axis != pb.Axis_RA && a.Axis != pb.Axis_DEC {
			continue
		}
		if a.Stale {
			return true
		}
	}
	if old == nil {
		return false
	}
	if old.Session != 0 && now.Session != old.Session || old.Armed && !now.Armed {
		return true
	}
	for _, a := range old.Axes {
		if a.Axis != pb.Axis_RA && a.Axis != pb.Axis_DEC {
			continue
		}
		found := false
		for _, b := range now.Axes {
			if a.Axis == b.Axis {
				found = true
				if a.Enabled && !b.Enabled {
					return true
				}
			}
		}
		if !found {
			return true
		}
	}
	return false
}

func focusUnsafe(old, now *pb.StatusResponse) bool {
	if now == nil {
		return false
	}
	var prev, next *pb.AxisState
	if old != nil {
		for _, a := range old.Axes {
			if a.Axis == pb.Axis_FOCUS {
				prev = a
			}
		}
	}
	for _, a := range now.Axes {
		if a.Axis == pb.Axis_FOCUS {
			next = a
		}
	}
	return next != nil && next.Stale || prev != nil && (next == nil || prev.Enabled && !next.Enabled)
}
