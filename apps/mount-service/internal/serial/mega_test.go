package serial

import (
	"context"
	"mount-service/internal/device"
	"strings"
	"testing"
	"time"
)

func TestMegaAndRetainedUnoProfiles(t *testing.T) {
	for _, tt := range []struct {
		name, fw, board string
		focus           bool
		make            func() device.Adapter
	}{
		{"default-mega", "1.3.0", "MEGA2560", true, NewSimulator},
		{"explicit-mega", "1.3.0", "MEGA2560", true, NewMegaSimulator},
		{"uno-focus", "1.1.0", "UNO", true, NewUnoFocusSimulator},
		{"uno-legacy", "1.0.0", "UNO", false, NewLegacySimulator},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := tt.make()
			if err := a.Start(context.Background()); err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			s := a.Snapshot()
			if s.State != device.Ready || !s.Identity.Simulated || s.Identity.Firmware != tt.fw || s.Identity.Board != tt.board || s.Identity.Protocol != 1 || s.Identity.Capabilities["focus"] != tt.focus {
				t.Fatalf("wrong verified identity %+v", s.Identity)
			}
			if s.System.Armed {
				t.Fatal("startup autoarmed")
			}
			for _, axis := range s.Axes {
				if axis.Enabled || axis.Energized || axis.Position != 0 || axis.Rate != 0 {
					t.Fatal("startup motion/enable")
				}
			}
		})
	}
}
func TestMegaBoardMismatchNeverSendsHeartbeatOrArm(t *testing.T) {
	for _, tt := range []struct{ fw, board string }{{"1.3.0", "UNO"}, {"1.3.0", "MEGA1280"}, {"1.3.0", "NANO"}, {"1.1.0", "MEGA2560"}} {
		t.Run(tt.fw+"-"+tt.board, func(t *testing.T) {
			p := &spyPort{Transport: newSimPortIdentity(true, tt.fw, tt.board)}
			cfg := testConfig(func(context.Context) (Transport, error) { return p, nil })
			cfg.ReconnectDelay = time.Second
			a, err := New(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if err = a.Start(context.Background()); err != nil {
				t.Fatal(err)
			}
			until := time.Now().Add(time.Second)
			seenINFO := false
			for time.Now().Before(until) {
				_, lines := p.all()
				for _, line := range lines {
					if strings.HasSuffix(line, " INFO\n") {
						seenINFO = true
					}
				}
				if seenINFO {
					break
				}
				time.Sleep(time.Millisecond)
			}
			if !seenINFO {
				a.Close()
				t.Fatal("did not exercise INFO identity boundary")
			}
			time.Sleep(30 * time.Millisecond)
			if a.Snapshot().State == device.Ready {
				a.Close()
				t.Fatal("unapproved board became Ready")
			}
			a.Close()
			_, lines := p.all()
			for _, line := range lines {
				if strings.Contains(line, "PING") || strings.Contains(line, "ARM") || strings.Contains(line, "MOVE") || strings.Contains(line, "RATE") {
					t.Fatalf("unsafe TX before verified identity: %q", line)
				}
			}
		})
	}
}
func TestMegaClosedBootProfiles(t *testing.T) {
	for _, line := range []string{"EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.2.0", "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.2.1", "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.4.0", "EVENT 0 0 BOOT EQ3Controller proto=2 fw=1.3.0", "EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.3.0 board=MEGA1280"} {
		if _, ok := profileForBoot(line); ok {
			t.Fatalf("accepted unpinned BOOT: %s", line)
		}
		if _, err := parseFrame(line); err == nil {
			t.Fatalf("codec accepted unpinned BOOT: %s", line)
		}
	}
}
