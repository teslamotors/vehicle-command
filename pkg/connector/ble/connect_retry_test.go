package ble

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// A connection attempt that keeps failing must not be retried in a tight loop: without a pause the
// loop spins as fast as the scheduler allows, hammering the adapter and the log for as long as the
// caller's context lasts.
func TestFailedConnectionAttemptsBackOff(t *testing.T) {
	original := connectToVehicle
	defer func() { connectToVehicle = original }()

	var attempts int32
	connectToVehicle = func(context.Context, string, *ScanResult) (*Connection, bool, error) {
		atomic.AddInt32(&attempts, 1)
		return nil, true, errors.New("adapter refused the connection")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := NewConnectionFromScanResult(ctx, "VIN123", &ScanResult{LocalName: VehicleLocalName("VIN123")}); err == nil {
		t.Fatal("NewConnectionFromScanResult reported success")
	}

	// One attempt per second means a single attempt in this window. The bound is generous on
	// purpose: it fails the tight loop by orders of magnitude without depending on timing.
	if got := atomic.LoadInt32(&attempts); got > 5 {
		t.Fatalf("%d connection attempts in 300ms: the loop is not backing off", got)
	}
}
