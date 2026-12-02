package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	pb "mount-service/gen/mount/v1"
)

type Axis struct {
	MaxRate        uint32  `json:"max_rate_mhz"`
	Acceleration   uint32  `json:"acceleration_mhz_per_s"`
	LimitsEnabled  bool    `json:"limits_enabled"`
	Low            int64   `json:"low_steps"`
	High           int64   `json:"high_steps"`
	StepsPerDegree float64 `json:"steps_per_degree"`
}
type Focus struct {
	Axis
	HoldMode       string `json:"hold_mode"`
	AutoOffDelayMS uint32 `json:"auto_off_delay_ms"`
	SettleMS       uint32 `json:"settle_ms"`
	MaxFiniteSteps uint32 `json:"max_finite_steps"`
}
type Config struct {
	Focus               Focus   `json:"focus"`
	Port                string  `json:"port"`
	ConfirmedFirmware   bool    `json:"confirmed_firmware"`
	Socket              string  `json:"socket"`
	HeartbeatIntervalMS uint32  `json:"heartbeat_interval_ms"`
	RequestTimeoutMS    uint32  `json:"request_timeout_ms"`
	PollIntervalMS      uint32  `json:"poll_interval_ms"`
	WatchdogMS          uint32  `json:"desired_watchdog_ms"`
	TrackingRate        int64   `json:"tracking_rate_mhz"`
	GuideFactor         float64 `json:"guide_factor"`
	RA                  Axis    `json:"ra"`
	DEC                 Axis    `json:"dec"`
	MaxClients          int     `json:"max_clients"`
	MaxOperations       int     `json:"max_operations"`
	QueueSize           int     `json:"queue_size"`
	Simulate            bool    `json:"simulate"`
}

func Default() Config {
	return Config{Focus: Focus{Axis: Axis{MaxRate: 200000, Acceleration: 200000}, HoldMode: "AUTO_OFF", AutoOffDelayMS: 500, SettleMS: 20, MaxFiniteSteps: 20}, HeartbeatIntervalMS: 200, RequestTimeoutMS: 500, PollIntervalMS: 1000, WatchdogMS: 1000, TrackingRate: 139046, GuideFactor: .5, RA: Axis{MaxRate: 625000, Acceleration: 250000, StepsPerDegree: 33280}, DEC: Axis{MaxRate: 312500, Acceleration: 250000, StepsPerDegree: 16640}, MaxClients: 128, MaxOperations: 1024, QueueSize: 32}
}
func Load(path string) (Config, error) {
	c := Default()
	if path == "" {
		return c, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 65537))
	d.DisallowUnknownFields()
	if err = d.Decode(&c); err != nil {
		return c, err
	}
	var extra any
	if err = d.Decode(&extra); err != io.EOF {
		return c, fmt.Errorf("configuration must contain one JSON object")
	}
	return c, c.Validate()
}
func (c Config) Validate() error {
	if c.HeartbeatIntervalMS < 50 || c.HeartbeatIntervalMS > 250 || c.RequestTimeoutMS < 500 || c.RequestTimeoutMS > 5000 || c.PollIntervalMS < 250 || c.WatchdogMS < 500 || c.WatchdogMS > 10000 {
		return fmt.Errorf("invalid serial timing: heartbeat50..250ms, reply500..5000ms, poll>=250ms, watchdog500..10000ms")
	}
	if c.HeartbeatIntervalMS+c.RequestTimeoutMS+100 >= c.WatchdogMS {
		return fmt.Errorf("watchdog must exceed heartbeat interval + request timeout +100ms margin")
	}
	if c.MaxClients < 1 || c.MaxClients > 4096 || c.MaxOperations < 4 || c.MaxOperations > 65536 || c.QueueSize < 1 || c.QueueSize > 256 {
		return fmt.Errorf("invalid bounded storage/queue sizes")
	}
	if c.TrackingRate == 0 || c.TrackingRate > int64(c.RA.MaxRate) || c.TrackingRate < -int64(c.RA.MaxRate) || c.GuideFactor <= 0 || c.GuideFactor > 1 {
		return fmt.Errorf("invalid tracking/guide configuration")
	}
	for _, a := range []Axis{c.RA, c.DEC} {
		if a.MaxRate == 0 || a.MaxRate > 1597444 || a.Acceleration == 0 || a.Acceleration > 2000000 || a.StepsPerDegree <= 0 || a.LimitsEnabled && a.Low >= a.High {
			return fmt.Errorf("invalid desired axis configuration")
		}
	}
	if c.Focus.MaxRate == 0 || c.Focus.MaxRate > 1597444 || c.Focus.Acceleration == 0 || c.Focus.Acceleration > 2000000 || c.Focus.MaxFiniteSteps == 0 || c.Focus.LimitsEnabled && c.Focus.Low >= c.Focus.High || (c.Focus.HoldMode != "AUTO_OFF" && c.Focus.HoldMode != "HOLD") || c.Focus.AutoOffDelayMS > 60000 || c.Focus.SettleMS < 1 || c.Focus.SettleMS > 60000 {
		return fmt.Errorf("invalid desired focus configuration")
	}
	if c.Socket != "" && !filepath.IsAbs(c.Socket) {
		return fmt.Errorf("socket must be an absolute Unix path")
	}
	return nil
}
func (c Config) Axis(a pb.Axis) Axis {
	if a == pb.Axis_FOCUS {
		return c.Focus.Axis
	}
	if a == pb.Axis_DEC {
		return c.DEC
	}
	return c.RA
}
