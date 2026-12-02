package acceptance_test

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	pb "mount-service/gen/mount/v1"
)

func TestFocusExtensionPreservesReleasedProtobufNumbers(t *testing.T) {
	// Golden wire identifiers from the pre-FOCUS release. Additive fields are
	// allowed; reusing/reordering existing wire identifiers is not.
	enums := map[string]string{
		"Axis":           "AXIS_UNSPECIFIED RA DEC",
		"Scope":          "SCOPE_UNSPECIFIED AXIS MOUNT ALL",
		"Action":         "ACTION_UNSPECIFIED ARM DISARM ENABLE_AXIS DISABLE_AXIS SET_RATE MOVE_RELATIVE MOVE_TO PULSE_GUIDE STOP_AXIS STOP_MOUNT STOP_ALL EMERGENCY_STOP SET_POSITION CLEAR_FAULT SET_AXIS_CONFIGURATION SET_HEARTBEAT SET_TELEMETRY START_TRACKING STOP_TRACKING ACQUIRE_LEASE RENEW_LEASE RELEASE_LEASE SET_TRACKING_RATE",
		"OperationState": "OPERATION_UNSPECIFIED PENDING RUNNING COMPLETED CANCELLED FAILED UNKNOWN",
		"Source":         "SOURCE_UNSPECIFIED DESIRED CONFIRMED SOURCE_UNKNOWN",
	}
	for name, words := range enums {
		enum := (&pb.Mutation{}).ProtoReflect().Descriptor().ParentFile().Enums().ByName(protoreflect.Name(name))
		if enum == nil {
			t.Fatalf("released enum missing: %s", name)
		}
		for n, word := range strings.Fields(words) {
			v := enum.Values().ByName(protoreflect.Name(word))
			if v == nil || int(v.Number()) != n {
				t.Errorf("released %s.%s changed from %d: %v", name, word, n, v)
			}
		}
	}
	fields := map[string]string{
		"Mutation":              "expected_service_instance_id client_instance_id client_request_id action axis rate_mhz delta_steps position_steps duration_ms axis_configuration value lease_token lease_generation lease_ttl_ms operator_authorized",
		"AxisConfiguration":     "set_max_rate max_rate_mhz set_acceleration acceleration_mhz_per_s set_limits limits_enabled low_steps high_steps",
		"Lease":                 "axis owner_client_instance_id token generation expires_at_unix_nano",
		"Operation":             "service_instance_id id client_instance_id client_request_id action axis state error_code message wire_session wire_request created_at_unix_nano updated_at_unix_nano lease",
		"OperationRequest":      "service_instance_id operation_id",
		"AxisRequest":           "axis",
		"InfoResponse":          "service_instance_id firmware protocol board axes capabilities simulated",
		"AxisState":             "axis enabled mode position_steps base_mhz correction_mhz rate_mhz target_steps remaining_steps pulse_remaining_ms max_rate_mhz acceleration_mhz_per_s limits_enabled received_at_unix_nano stale active_operation_id",
		"TrackingState":         "intent paused_by_manual target_rate_accepted target_rate_reached configured_rate_mhz",
		"StatusResponse":        "service_instance_id link_state session armed linked fault outputs last_heartbeat_unix_nano received_at_unix_nano stale axes tracking leases last_error event_sequence simulated",
		"ObservedInteger":       "value source session confirmed_at_unix_nano",
		"AxisConfigurationView": "axis desired max_rate_mhz acceleration_mhz_per_s limits_enabled bounds_known low_steps high_steps steps_per_degree preliminary_gearing",
		"Configuration":         "service_instance_id axes heartbeat_ms telemetry_ms desired_heartbeat_ms heartbeat_interval_ms request_timeout_ms tracking_rate_mhz guide_factor",
		"SubscribeRequest":      "after_sequence",
		"Event":                 "sequence service_instance_id kind status operation message",
	}
	for name, words := range fields {
		msg := (&pb.Mutation{}).ProtoReflect().Descriptor().ParentFile().Messages().ByName(protoreflect.Name(name))
		if msg == nil {
			t.Fatalf("released message missing: %s", name)
		}
		for i, word := range strings.Fields(words) {
			f := msg.Fields().ByName(protoreflect.Name(word))
			if f == nil || int(f.Number()) != i+1 {
				t.Errorf("released %s.%s changed from field %d: %v", name, word, i+1, f)
			}
		}
	}
	if pb.Axis_FOCUS != 3 || pb.Action_CLEAR_FOCUS_REFERENCE != 24 {
		t.Fatal("new focus identifiers must be additive 3/24")
	}
}
