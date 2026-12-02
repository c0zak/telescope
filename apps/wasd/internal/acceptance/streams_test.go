package acceptance

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"testing"
	"time"
	"wasd/internal/client"
	"wasd/internal/config"
	"wasd/internal/control"
)

type streamItem struct {
	event *pb.Event
	err   error
}

func (m *syntheticMount) serveStream(kind string, send func(*pb.Event) error, ctx context.Context) error {
	ch := make(chan streamItem, 8)
	m.mu.Lock()
	m.streamNext++
	id := m.streamNext
	if m.streams[kind] == nil {
		m.streams[kind] = map[int]chan streamItem{}
	}
	m.streams[kind][id] = ch
	m.streamCalls[kind]++
	epoch := m.epoch
	m.mu.Unlock()
	defer func() { m.mu.Lock(); delete(m.streams[kind], id); m.mu.Unlock() }()
	s, err := m.GetStatus(ctx, &pb.Empty{})
	if err != nil {
		return err
	}
	if err = send(&pb.Event{Sequence: 1, ServiceInstanceId: epoch, Kind: "SNAPSHOT", Status: s}); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case item := <-ch:
			if item.err != nil {
				return item.err
			}
			if err = send(item.event); err != nil {
				return err
			}
		}
	}
}
func (m *syntheticMount) SubscribeTelemetry(_ *pb.SubscribeRequest, s pb.Mount_SubscribeTelemetryServer) error {
	return m.serveStream("telemetry", s.Send, s.Context())
}
func (m *syntheticMount) SubscribeEvents(_ *pb.SubscribeRequest, s pb.Mount_SubscribeEventsServer) error {
	return m.serveStream("events", s.Send, s.Context())
}
func (m *syntheticMount) publish(kind string, event *pb.Event, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.streams[kind] {
		item := streamItem{err: err}
		if event != nil {
			item.event = proto.Clone(event).(*pb.Event)
		}
		select {
		case ch <- item:
		default:
			select {
			case <-ch:
			default:
			}
			ch <- item
		}
	}
}
func (m *syntheticMount) event(seq uint64) *pb.Event {
	s, _ := m.GetStatus(context.Background(), &pb.Empty{})
	return &pb.Event{Sequence: seq, ServiceInstanceId: s.ServiceInstanceId, Kind: "STATUS", Status: s}
}

func TestBothStreamsTriggerAuthoritativeReadWithoutWaitingForPoll(t *testing.T) {
	f := setupWith(t, func(cfg *config.Config) { cfg.PollIntervalMS = 1000; cfg.StaleAfterMS = 3000 }, nil)
	for i, kind := range []string{"telemetry", "events"} {
		want := int64(100 + i)
		f.m.mu.Lock()
		f.m.axes[pb.Axis_DEC].PositionSteps = want
		f.m.mu.Unlock()
		f.m.publish(kind, f.m.event(2), nil)
		d := time.Now().Add(500 * time.Millisecond)
		for time.Now().Before(d) {
			if st := f.c.Snapshot().Axes[pb.Axis_DEC].State; st != nil && st.PositionSteps == want {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if st := f.c.Snapshot().Axes[pb.Axis_DEC].State; st == nil || st.PositionSteps != want {
			t.Fatalf("%s notice did not trigger authoritative state refresh before 1s fallback poll", kind)
		}
	}
}

func TestStreamGapEpochAndErrorRevokeManualWithoutReplay(t *testing.T) {
	for _, cause := range []string{"gap", "epoch", "error"} {
		t.Run(cause, func(t *testing.T) {
			f := setup(t)
			f.manual()
			f.c.KeyDown(control.W, false)
			f.sent(pb.Axis_DEC, 50000)
			switch cause {
			case "gap":
				f.m.publish("telemetry", f.m.event(4), nil)
			case "epoch":
				f.m.mu.Lock()
				f.m.epoch = "synthetic-stream-epoch-2"
				f.m.armed = false
				clear(f.m.leases)
				f.m.mu.Unlock()
				f.m.publish("events", f.m.event(2), nil)
			case "error":
				f.m.publish("events", nil, status.Error(codes.Unavailable, "synthetic stream disconnected"))
			}
			f.until("stream invalidation clears manual", func() bool { return !f.c.Snapshot().ManualAllowed })
			time.Sleep(100 * time.Millisecond)
			renew := f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC)
			rate := f.m.count(pb.Action_SET_RATE, pb.Axis_DEC)
			time.Sleep(300 * time.Millisecond)
			f.c.KeyDown(control.W, true)
			if f.c.Snapshot().ManualAllowed || f.m.count(pb.Action_SET_RATE, pb.Axis_DEC) != rate || f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC) != renew {
				t.Fatal("stream reconnect/read resync automatically resumed old input/renewal")
			}
		})
	}
}

type heldWatcher struct {
	client.Transport
	pause    chan chan struct{}
	resume   chan struct{}
	observed chan client.Notice
}

func (w *heldWatcher) Watch(ctx context.Context) <-chan client.Notice {
	raw := w.Transport.(client.Watcher).Watch(ctx)
	out := make(chan client.Notice)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case ack := <-w.pause:
				close(ack)
				select {
				case <-ctx.Done():
					return
				case <-w.resume:
				}
			case n, ok := <-raw:
				if !ok {
					return
				}
				select {
				case w.observed <- n:
				default:
				}
				select {
				case out <- n:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func TestCoalescedTransientUnsafeStatusStillRevokesActiveManual(t *testing.T) {
	w := &heldWatcher{pause: make(chan chan struct{}), resume: make(chan struct{}), observed: make(chan client.Notice, 16)}
	f := setupWith(t, nil, func(tr client.Transport) client.Transport { w.Transport = tr; return w })
	f.until("both actual streams connected", func() bool {
		f.m.mu.Lock()
		defer f.m.mu.Unlock()
		return f.m.streamCalls["events"] > 0 && f.m.streamCalls["telemetry"] > 0
	})
	time.Sleep(40 * time.Millisecond)
	f.manual()
	f.c.KeyDown(control.W, false)
	f.sent(pb.Axis_DEC, 50000)
	ack := make(chan struct{})
	w.pause <- ack
	<-ack
	unsafe := f.m.event(2)
	unsafe.Status.Fault = "TRANSIENT_SYNTHETIC_FAULT"
	healthy := f.m.event(3)
	// The public Watch consumer is paused; the production client must coalesce
	// two contiguous real stream messages, retaining invalidation in its queue1.
	f.m.publish("telemetry", unsafe, nil)
	f.m.publish("telemetry", healthy, nil)
	time.Sleep(100 * time.Millisecond)
	close(w.resume)
	f.until("transient unsafe retained despite healthy latest sample", func() bool { return !f.c.Snapshot().ManualAllowed })
	time.Sleep(100 * time.Millisecond)
	renew := f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC)
	time.Sleep(200 * time.Millisecond)
	if f.c.Snapshot().ManualAllowed || f.m.count(pb.Action_RENEW_LEASE, pb.Axis_DEC) != renew {
		t.Fatal("healthy latest sample auto-restored manual/renewal after transient fault")
	}
	found := false
	for {
		select {
		case n := <-w.observed:
			if n.Sequence == 3 && n.Invalid {
				found = true
			}
		default:
			if !found {
				t.Fatal("did not observe contiguous healthy sequence3 carrying sticky invalidation")
			}
			return
		}
	}
}
