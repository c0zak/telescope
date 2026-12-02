package control

import pb "mount-service/gen/mount/v1"

// Audit is intentionally bounded/nonblocking. A slow journal never stalls
// serial admission, lease revocation or heartbeat; loss is counted explicitly.
type AuditRecord struct {
	Kind      string
	Operation *pb.Operation
	Request   *pb.Mutation
	Message   string
	Session   uint32
	LinkState string
}

func (c *Controller) Audit() <-chan AuditRecord { return c.audit }
func (c *Controller) AuditDropped() uint64      { return c.auditDropped.Load() }
func (c *Controller) record(r AuditRecord) {
	select {
	case c.audit <- r:
	default:
		c.auditDropped.Add(1)
	}
}
