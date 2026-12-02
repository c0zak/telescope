package client

import (
	"context"
	"path/filepath"
	"testing"

	pb "mount-service/gen/mount/v1"
)

func TestIdentityPersistsAndLiveDispatcherCannotShareIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private", "identity.json")
	lock, err := lockInstance(path)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := lockInstance(path); err == nil {
		other.Close()
		t.Fatal("second live dispatcher accepted")
	}
	a, n, err := nextIdentity(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	lock.Close()
	lock, err = lockInstance(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	b, m, err := nextIdentity(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if a != b || m != n+1 {
		t.Fatalf("identity/counter changed unsafely: %s %d -> %s %d", a, n, b, m)
	}
}
func TestLeaseOwnerAndSafetyLanes(t *testing.T) {
	for _, axis := range []pb.Axis{pb.Axis_RA, pb.Axis_DEC} {
		owner := Lane(&pb.Mutation{Action: pb.Action_ACQUIRE_LEASE, Axis: axis})
		for _, action := range []pb.Action{pb.Action_SET_RATE, pb.Action_RENEW_LEASE, pb.Action_RELEASE_LEASE} {
			if Lane(&pb.Mutation{Action: action, Axis: axis}) != owner {
				t.Fatal("lease owner domain changed")
			}
		}
		if owner == Lane(&pb.Mutation{Action: pb.Action_EMERGENCY_STOP}) {
			t.Fatal("safety serialized behind owner")
		}
	}
	if Lane(&pb.Mutation{Axis: pb.Axis_RA}) == Lane(&pb.Mutation{Axis: pb.Axis_DEC}) {
		t.Fatal("axis identities collide")
	}
}
