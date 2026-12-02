package service

import (
	"context"
	pb "mount-service/gen/mount/v1"
	"mount-service/internal/control"
)

type Server struct {
	pb.UnimplementedMountServer
	c *control.Controller
}

func NewServer(c *control.Controller) *Server { return &Server{c: c} }
func (s *Server) GetInfo(context.Context, *pb.Empty) (*pb.InfoResponse, error) {
	return s.c.GetInfo(), nil
}
func (s *Server) GetCapabilities(context.Context, *pb.Empty) (*pb.InfoResponse, error) {
	return s.c.GetInfo(), nil
}
func (s *Server) GetStatus(context.Context, *pb.Empty) (*pb.StatusResponse, error) {
	return s.c.GetStatus(), nil
}
func (s *Server) GetAxisStatus(_ context.Context, r *pb.AxisRequest) (*pb.AxisState, error) {
	return s.c.GetAxisStatus(r.Axis)
}
func (s *Server) GetConfiguration(context.Context, *pb.Empty) (*pb.Configuration, error) {
	return s.c.GetConfiguration(), nil
}
func (s *Server) Execute(ctx context.Context, r *pb.Mutation) (*pb.Operation, error) {
	return s.c.Execute(ctx, r)
}
func (s *Server) GetOperation(_ context.Context, r *pb.OperationRequest) (*pb.Operation, error) {
	return s.c.GetOperation(r.ServiceInstanceId, r.OperationId)
}
func (s *Server) WaitOperation(ctx context.Context, r *pb.OperationRequest) (*pb.Operation, error) {
	return s.c.WaitOperation(ctx, r.ServiceInstanceId, r.OperationId)
}
func (s *Server) SubscribeTelemetry(r *pb.SubscribeRequest, stream pb.Mount_SubscribeTelemetryServer) error {
	return s.stream(r.AfterSequence, stream.Context(), stream.Send)
}
func (s *Server) SubscribeEvents(r *pb.SubscribeRequest, stream pb.Mount_SubscribeEventsServer) error {
	return s.stream(r.AfterSequence, stream.Context(), stream.Send)
}
func (s *Server) stream(after uint64, ctx context.Context, send func(*pb.Event) error) error {
	ch, cancel := s.c.Subscribe()
	defer cancel()
	snapshot := s.c.GetStatus()
	if after > snapshot.EventSequence {
		after = snapshot.EventSequence
	}
	if err := send(&pb.Event{Sequence: snapshot.EventSequence, ServiceInstanceId: snapshot.ServiceInstanceId, Kind: "SNAPSHOT", Status: snapshot}); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case e := <-ch:
			if e.Sequence > after {
				if err := send(e); err != nil {
					return err
				}
			}
		}
	}
}
