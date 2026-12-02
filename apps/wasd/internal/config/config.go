package config

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
)

// Preferences contain client policy only. Controller limits/gearing always come
// from confirmed Mount Service state and are never copied into this file.
type Config struct {
	RateFocus          int64   `json:"rate_focus_mhz"`
	PrecisionFocusRate int64   `json:"precision_focus_rate_mhz"`
	InvertFocus        bool    `json:"invert_focus"`
	Socket             string  `json:"socket"`
	IdentityFile       string  `json:"identity_file"`
	InvertRA           bool    `json:"invert_ra"`
	InvertDEC          bool    `json:"invert_dec"`
	RateRA             int64   `json:"rate_ra_mhz"`
	RateDEC            int64   `json:"rate_dec_mhz"`
	PrecisionFactor    float64 `json:"precision_factor"`
	SpeedStep          float64 `json:"speed_step"`
	RPCDeadlineMS      uint32  `json:"rpc_deadline_ms"`
	PollIntervalMS     uint32  `json:"poll_interval_ms"`
	StaleAfterMS       uint32  `json:"stale_after_ms"`
	LeaseTTLMS         uint32  `json:"lease_ttl_ms"`
	RenewEveryMS       uint32  `json:"renew_every_ms"`
	Width, Height      float32
}

func Default() Config {
	cache, _ := os.UserCacheDir()
	return Config{RateFocus: 100000, PrecisionFocusRate: 20000, Socket: fmt.Sprintf("/run/user/%d/mount-service/mount.sock", os.Getuid()), IdentityFile: filepath.Join(cache, "eq3-wasd", "identity.json"), RateRA: 100000, RateDEC: 50000, PrecisionFactor: .2, SpeedStep: 1.25, RPCDeadlineMS: 1500, PollIntervalMS: 200, StaleAfterMS: 3000, LeaseTTLMS: 2000, RenewEveryMS: 400, Width: 720, Height: 600}
}
func (c Config) Validate() error {
	if !filepath.IsAbs(c.Socket) || !filepath.IsAbs(c.IdentityFile) {
		return fmt.Errorf("socket and identity_file must be absolute paths")
	}
	if c.RateRA <= 0 || c.RateDEC <= 0 || c.RateFocus <= 0 || c.PrecisionFocusRate <= 0 {
		return fmt.Errorf("preferred manual rates must be positive STEP mHz")
	}
	if math.IsNaN(c.PrecisionFactor) || math.IsInf(c.PrecisionFactor, 0) || c.PrecisionFactor <= 0 || c.PrecisionFactor > 1 || math.IsNaN(c.SpeedStep) || math.IsInf(c.SpeedStep, 0) || c.SpeedStep <= 1 || c.SpeedStep > 10 {
		return fmt.Errorf("invalid precision factor or speed step")
	}
	if c.RPCDeadlineMS < 100 || c.RPCDeadlineMS > 5000 || c.PollIntervalMS < 50 || c.PollIntervalMS > 1000 || c.StaleAfterMS < 1000 || c.StaleAfterMS > 10000 {
		return fmt.Errorf("invalid client timeout/freshness policy")
	}
	if c.LeaseTTLMS < 1000 || c.LeaseTTLMS > 10000 || c.RenewEveryMS < 100 || c.RenewEveryMS*3 >= c.LeaseTTLMS {
		return fmt.Errorf("lease TTL must allow at least three renewal intervals")
	}
	return nil
}
func Load(path string) (Config, error) {
	c := Default()
	if path == "" {
		return c, c.Validate()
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
	var more any
	if err = d.Decode(&more); err != io.EOF {
		return c, fmt.Errorf("configuration must be a single bounded JSON object")
	}
	return c, c.Validate()
}
func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}
