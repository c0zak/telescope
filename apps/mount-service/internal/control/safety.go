package control

import (
	"context"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/device"
	"time"
)

// Queue exhaustion never loses a stop obligation. One coalesced ESTOP latch has
// priority over the bounded urgent queue and cannot itself overflow.
func (c *Controller) latchSafety(j *job, reason string) {
	c.mu.Lock()
	c.safetyFault = true
	c.latchPending = true
	c.mu.Unlock()
	c.clearAll(reason, pb.OperationState_UNKNOWN)
	if j != nil && !j.internal {
		_, _ = c.registry.Update(j.id, func(o *pb.Operation) {
			o.State = pb.OperationState_UNKNOWN
			o.ErrorCode = reason
			o.Message = "global ESTOP is latched; physical stop is not yet confirmed"
		})
		select {
		case j.reply <- struct{}{}:
		default:
		}
	}
	select {
	case c.estopLatch <- struct{}{}:
	default:
	}
}
func (c *Controller) urgentWorker() {
	defer c.wg.Done()
	for {
		select {
		case <-c.estopLatch:
			c.runLatchedStop()
			continue
		default:
		}
		select {
		case <-c.ctx.Done():
			return
		case <-c.estopLatch:
			c.runLatchedStop()
		case j := <-c.urgent:
			c.executeJob(j)
		}
	}
}
func (c *Controller) runLatchedStop() {
	ctx, cancel := context.WithTimeout(c.ctx, time.Duration(c.cfg.RequestTimeoutMS+500)*time.Millisecond)
	defer cancel()
	_, err := c.adapter.Send(ctx, device.Command{Kind: device.Estop})
	if err == nil {
		_, _ = c.adapter.Send(ctx, device.Command{Kind: device.Status})
		c.publish("", "OVERFLOW_ESTOP_CONFIRMED")
	} else {
		// No ACK means no claim that hardware stopped. Closing transport also ends
		// PING; firmware watchdog is the fallback. This poisoned adapter needs an
		// explicit service restart; no control command is silently retried.
		_ = c.adapter.Close()
		c.publish("", "OVERFLOW_STOP_UNCONFIRMED_TRANSPORT_CLOSED")
	}
	c.mu.Lock()
	c.latchPending = false
	c.mu.Unlock()
}

func (c *Controller) stopDone(j *job) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for a, g := range j.stopGens {
		if c.stopObligations[a] == g {
			delete(c.stopObligations, a)
		}
	}
}
