package control

import (
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/config"
	"mount-service/internal/device"
	"testing"
	"time"
)

func TestLeaseAuthorityIsPrivateMonotonicDeadline(t *testing.T) {
	c := New(nil, config.Default())
	r := &pb.Mutation{ClientInstanceId: "owner", Axis: pb.Axis_RA, LeaseToken: "token", LeaseGeneration: 7}
	c.leases[device.RA] = &pb.Lease{Axis: pb.Axis_RA, OwnerClientInstanceId: "owner", Token: "token", Generation: 7, ExpiresAtUnixNano: 1}
	c.leaseDeadlines[device.RA] = time.Now().Add(time.Second)
	if _, err := c.lease(r, device.RA); err != nil {
		t.Fatal("display-only past wall timestamp incorrectly expired live monotonic lease", err)
	}
	c.leases[device.RA].ExpiresAtUnixNano = time.Now().Add(24 * time.Hour).UnixNano()
	c.leaseDeadlines[device.RA] = time.Now().Add(-time.Millisecond)
	if _, err := c.lease(r, device.RA); err == nil {
		t.Fatal("future public wall timestamp prolonged an expired private lease")
	}
}
