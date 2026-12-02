package control

import (
	"context"
	"google.golang.org/protobuf/proto"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/device"
	"time"
)

func (c *Controller) events() {
	defer c.wg.Done()
	for {
		select {
		case <-c.ctx.Done():
			return
		case e, ok := <-c.adapter.Events():
			if !ok {
				return
			}
			c.onEvent(e)
		}
	}
}
func (c *Controller) onEvent(e device.Event) {
	s := c.adapter.Snapshot()
	if e.Session != 0 && e.Session != s.Session {
		return
	}
	c.mu.Lock()
	changed := (c.lastSession != 0 && s.Session != c.lastSession) || (c.lastLink == device.Ready && s.State != device.Ready)
	c.lastSession = s.Session
	c.lastLink = s.State
	c.mu.Unlock()
	if changed {
		c.clearAll("LINK_OR_SESSION_CHANGED", pb.OperationState_UNKNOWN)
	}
	switch e.Kind {
	case device.EventFault:
		if e.Code == "LINK_LOST" {
			c.clearAll("LINK_LOST", pb.OperationState_UNKNOWN)
		} else {
			c.revoke(&job{}, true)
			c.cancelActive("", "FAULT:"+e.Code)
			c.publish("", "FAULT:"+e.Code)
		}
	case device.EventBoot, device.EventUncertain:
		c.clearAll(string(e.Kind)+":"+e.Code, pb.OperationState_UNKNOWN)
	case device.EventDone, device.EventCancelled, device.EventError:
		key := wireKey{e.Session, e.Request}
		c.mu.Lock()
		id := c.wire[key]
		if id == "" {
			if len(c.early) >= 32 {
				for k := range c.early {
					delete(c.early, k)
					break
				}
			}
			c.early[key] = e
			c.mu.Unlock()
			return
		}
		delete(c.wire, key)
		delete(c.active, id)
		c.mu.Unlock()
		_, _ = c.registry.Update(id, func(o *pb.Operation) {
			switch e.Kind {
			case device.EventDone:
				o.State = pb.OperationState_COMPLETED
			case device.EventCancelled:
				o.State = pb.OperationState_CANCELLED
			default:
				o.State = pb.OperationState_FAILED
				o.ErrorCode = e.Code
			}
		})
		c.publish(id, "")
	default:
		c.publish("", "")
	}
}
func (c *Controller) expiry() {
	defer c.wg.Done()
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case now := <-t.C:
			s := c.adapter.Snapshot()
			c.mu.Lock()
			changed := (c.lastSession != 0 && s.Session != c.lastSession) || (c.lastLink == device.Ready && s.State != device.Ready)
			c.lastSession = s.Session
			c.lastLink = s.State
			var expired []*job
			for a := range c.leases {
				if !now.Before(c.leaseDeadlines[a]) {
					delete(c.leases, a)
					delete(c.leaseDeadlines, a)
					c.generation[a]++
					c.stopObligations[a] = c.generation[a]
					for _, p := range c.pending {
						if p.axis == a {
							p.cancel()
						}
					}
					j := &job{req: &pb.Mutation{Action: pb.Action_RELEASE_LEASE, Axis: protoAxis(a)}, axis: a, gen: c.generation[a], global: c.global, internal: true, stopGens: map[device.Axis]uint64{a: c.generation[a]}, restore: a == device.RA && c.tracking}
					expired = append(expired, j)
				}
			}
			c.mu.Unlock()
			if changed {
				c.clearAll("LINK_OR_SESSION_CHANGED", pb.OperationState_UNKNOWN)
			}
			for _, j := range expired {
				select {
				case c.urgent <- j:
				default:
					c.latchSafety(nil, "EXPIRY_QUEUE_OVERFLOW")
				}
			}
			c.publish("", "")
		}
	}
}

// Lease expiry has already revoked the token before this I/O is scheduled.
func (c *Controller) expireJob(ctx context.Context, j *job) error {
	if _, err := c.send(ctx, j, device.Command{Kind: device.Stop, Axis: j.axis, Scope: device.ScopeAxis}); err != nil {
		return err
	}
	c.cancelActive(j.axis, "LEASE_EXPIRED")
	c.stopDone(j)
	return c.restore(ctx, j)
}
func (c *Controller) GetOperation(instance, id string) (*pb.Operation, error) {
	if instance != c.instance {
		return nil, wrongInstance()
	}
	return c.registry.Get(id)
}
func (c *Controller) WaitOperation(ctx context.Context, instance, id string) (*pb.Operation, error) {
	if instance != c.instance {
		return nil, wrongInstance()
	}
	return c.registry.Wait(ctx, id)
}
func (c *Controller) Subscribe() (<-chan *pb.Event, func()) {
	c.mu.Lock()
	c.nextSubscriber++
	id := c.nextSubscriber
	ch := make(chan *pb.Event, 1)
	c.subscribers[id] = ch
	c.mu.Unlock()
	return ch, func() { c.mu.Lock(); delete(c.subscribers, id); c.mu.Unlock() }
}
func (c *Controller) publish(opID, message string) {
	var op *pb.Operation
	if opID != "" {
		op, _ = c.registry.Get(opID)
	}
	s := c.GetStatus()
	if op != nil || message != "" {
		c.record(AuditRecord{Kind: "controller_event", Operation: op, Message: message, Session: s.Session, LinkState: s.LinkState})
	}
	c.mu.Lock()
	c.sequence++
	seq := c.sequence
	s.EventSequence = seq
	e := &pb.Event{Sequence: seq, ServiceInstanceId: c.instance, Kind: "STATE", Status: s, Operation: op, Message: message}
	if op != nil {
		e.Kind = "OPERATION"
	}
	for _, ch := range c.subscribers {
		copy := proto.Clone(e).(*pb.Event)
		select {
		case ch <- copy:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- copy:
			default:
			}
		}
	}
	c.mu.Unlock()
}
