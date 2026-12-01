//go:build !linux || (!amd64 && !arm64)

package linux

import "fmt"

func openLoopbackControl() (loopbackControl, error) {
	return nil, fmt.Errorf("loopback provisioning supports Linux amd64/arm64 only")
}
