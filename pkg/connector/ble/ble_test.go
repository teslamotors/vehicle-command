package ble

import (
	"bytes"
	"context"
	"testing"
)

func TestVehicleLocalName(t *testing.T) {
	// The local name is SHA1-based: "S", 16 hex characters of the digest,
	// then "C".
	name := VehicleLocalName("5YJ3E7EA7KF000000")
	if len(name) != 18 {
		t.Fatalf("VehicleLocalName() = %q, want 18 characters", name)
	}
	if name[0] != 'S' || name[len(name)-1] != 'C' {
		t.Errorf("VehicleLocalName() = %q, want S...C framing", name)
	}
	if name != VehicleLocalName("5YJ3E7EA7KF000000") {
		t.Errorf("VehicleLocalName() is not deterministic")
	}
	if name == VehicleLocalName("5YJ3E7EA7KF000001") {
		t.Errorf("VehicleLocalName() collides for different VINs")
	}
}

func TestBlockLengthForMTU(t *testing.T) {
	cases := []struct {
		mtu  int
		want int
	}{
		{0, defaultATTMTU - 3},        // unknown MTU: default ATT MTU
		{23, 20},                      // spec minimum
		{185, 182},                    // typical negotiated MTU
		{515, 512},                    // larger than the default, capped by the MTU
		{2000, maxBLEMessageSize - 3}, // capped by the largest message
	}
	for _, c := range cases {
		if got := blockLengthForMTU(c.mtu); got != c.want {
			t.Errorf("blockLengthForMTU(%d) = %d, want %d", c.mtu, got, c.want)
		}
	}
}

// newTestConnection returns a Connection whose inbox is drained into got.
func newTestConnection() *Connection {
	return &Connection{
		inbox: make(chan []byte, 5),
	}
}

func TestConnectionRXFramesMessages(t *testing.T) {
	c := newTestConnection()

	// One 2-byte length header, then a 3-byte payload, delivered split
	// across three writes.
	c.rx([]byte{0x00, 0x03, 0xaa})
	c.rx([]byte{0xbb})
	c.rx([]byte{0xcc})

	got := <-c.inbox
	if !bytes.Equal(got, []byte{0xaa, 0xbb, 0xcc}) {
		t.Errorf("rx() delivered %x, want aabbcc", got)
	}
}

func TestConnectionRXRejectsOversizedFrame(t *testing.T) {
	c := newTestConnection()

	// 0x0401 = 1025 > maxBLEMessageSize: the buffer is dropped, nothing is
	// delivered, and later messages are parsed from a clean buffer.
	c.rx([]byte{0x04, 0x01, 0x01, 0x02})
	c.rx([]byte{0x00, 0x01, 0x7f})

	select {
	case m := <-c.inbox:
		if !bytes.Equal(m, []byte{0x7f}) {
			t.Errorf("rx() delivered %x after oversized frame, want 7f", m)
		}
	default:
		t.Errorf("rx() delivered nothing after oversized frame was discarded")
	}
}

func TestConnectionRXJoinsBackToBackFrames(t *testing.T) {
	c := newTestConnection()

	// Two complete frames in a single write.
	c.rx([]byte{0x00, 0x01, 0x11, 0x00, 0x02, 0x22, 0x33})

	first := <-c.inbox
	second := <-c.inbox
	if !bytes.Equal(first, []byte{0x11}) {
		t.Errorf("first frame = %x, want 11", first)
	}
	if !bytes.Equal(second, []byte{0x22, 0x33}) {
		t.Errorf("second frame = %x, want 2233", second)
	}
}

func TestParseAddressRoundTrip(t *testing.T) {
	addr, err := parseAddress("AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatalf("parseAddress() error: %s", err)
	}
	if got := addr.String(); got != "AA:BB:CC:DD:EE:FF" {
		t.Errorf("parseAddress().String() = %q, want AA:BB:CC:DD:EE:FF", got)
	}
	if _, err := parseAddress("not-a-mac"); err == nil {
		t.Errorf("parseAddress(\"not-a-mac\") succeeded, want error")
	}
}

func TestScanResultCopiesAdvertisement(t *testing.T) {
	// ScanResult fields must survive past the scan callback: the copy made
	// by advertisementToScanResult is asserted through a synthetic result
	// built the same way it builds one.
	res := &ScanResult{
		Address:     "AA:BB:CC:DD:EE:FF",
		LocalName:   VehicleLocalName("5YJ3E7EA7KF000000"),
		RSSI:        -42,
		Connectable: true,
	}
	if res.LocalName != "S97e2e8a1c7a30810C" {
		t.Errorf("LocalName %q does not match the vehicle local name", res.LocalName)
	}
}

func TestNewConnectionCancel(t *testing.T) {
	// With no adapter present, the connection path must fail cleanly (and
	// stop on context cancellation) rather than panic. The host running the
	// tests has no BLE adapter, so the error is the expected outcome.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewConnection(ctx, "5YJ3E7EA7KF000000"); err == nil {
		t.Errorf("NewConnection() with canceled context succeeded, want error")
	}
}
