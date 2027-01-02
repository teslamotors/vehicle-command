package ble

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/go-ble/ble"
)

type mockBLEDevice struct {
	ble.Device
	dialClient ble.Client
	dialErr    error
}

func (m *mockBLEDevice) Dial(_ context.Context, _ ble.Addr) (ble.Client, error) {
	if m.dialErr != nil {
		return nil, m.dialErr
	}
	return m.dialClient, nil
}

type mockBLEClient struct {
	ble.Client
	addr           ble.Addr
	services       []*ble.Service
	servicesErr    error
	chars          []*ble.Characteristic
	charsErr       error
	descriptorsErr error
	subscribeErr   error
	mtu            int
	mtuErr         error
	writeErr       error
	writes         [][]byte
	cancelCalls    int
	clearSubCalls  int
}

func (c *mockBLEClient) Addr() ble.Addr {
	if c.addr != nil {
		return c.addr
	}
	return ble.NewAddr("00:11:22:33:44:55")
}

func (c *mockBLEClient) DiscoverServices(_ []ble.UUID) ([]*ble.Service, error) {
	if c.servicesErr != nil {
		return nil, c.servicesErr
	}
	return c.services, nil
}

func (c *mockBLEClient) DiscoverCharacteristics(_ []ble.UUID, _ *ble.Service) ([]*ble.Characteristic, error) {
	if c.charsErr != nil {
		return nil, c.charsErr
	}
	return c.chars, nil
}

func (c *mockBLEClient) DiscoverDescriptors(_ []ble.UUID, _ *ble.Characteristic) ([]*ble.Descriptor, error) {
	if c.descriptorsErr != nil {
		return nil, c.descriptorsErr
	}
	return nil, nil
}

func (c *mockBLEClient) Subscribe(_ *ble.Characteristic, _ bool, _ ble.NotificationHandler) error {
	return c.subscribeErr
}

func (c *mockBLEClient) ExchangeMTU(_ int) (int, error) {
	return c.mtu, c.mtuErr
}

func (c *mockBLEClient) WriteCharacteristic(_ *ble.Characteristic, value []byte, _ bool) error {
	if c.writeErr != nil {
		return c.writeErr
	}
	c.writes = append(c.writes, append([]byte{}, value...))
	return nil
}

func (c *mockBLEClient) CancelConnection() error {
	c.cancelCalls++
	return nil
}

func (c *mockBLEClient) ClearSubscriptions() error {
	c.clearSubCalls++
	return nil
}

func newReadyMockClient() *mockBLEClient {
	return &mockBLEClient{
		services: []*ble.Service{{UUID: vehicleServiceUUID}},
		chars: []*ble.Characteristic{
			{UUID: toVehicleUUID},
			{UUID: fromVehicleUUID},
		},
		mtu: 247,
	}
}

func setMockDevice(t *testing.T, dev ble.Device) {
	t.Helper()
	mu.Lock()
	prev := device
	device = dev
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		device = prev
		mu.Unlock()
	})
}

func TestTryToConnectCancelsConnectionOnSetupFailure(t *testing.T) {
	const vin = "5YJ3E1EA1KF000001"
	target := &ScanResult{
		Address:     "00:11:22:33:44:55",
		LocalName:   VehicleLocalName(vin),
		Connectable: true,
	}

	cases := []struct {
		name   string
		mutate func(*mockBLEClient)
	}{
		{
			name:   "DiscoverServices error",
			mutate: func(c *mockBLEClient) { c.servicesErr = errors.New("services failed") },
		},
		{
			name:   "no services discovered",
			mutate: func(c *mockBLEClient) { c.services = nil },
		},
		{
			name:   "DiscoverCharacteristics error",
			mutate: func(c *mockBLEClient) { c.charsErr = errors.New("chars failed") },
		},
		{
			name:   "DiscoverDescriptors error",
			mutate: func(c *mockBLEClient) { c.descriptorsErr = errors.New("descriptors failed") },
		},
		{
			name:   "missing rx characteristic",
			mutate: func(c *mockBLEClient) { c.chars = []*ble.Characteristic{{UUID: toVehicleUUID}} },
		},
		{
			name:   "Subscribe error",
			mutate: func(c *mockBLEClient) { c.subscribeErr = errors.New("subscribe failed") },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newReadyMockClient()
			tc.mutate(client)
			setMockDevice(t, &mockBLEDevice{dialClient: client})

			conn, retry, err := tryToConnect(context.Background(), vin, target)
			if err == nil || !retry || conn != nil {
				t.Fatalf("tryToConnect() = (%v, %v, %v), want (nil, true, non-nil err)", conn, retry, err)
			}
			if client.cancelCalls != 1 {
				t.Errorf("CancelConnection calls = %d, want 1", client.cancelCalls)
			}
		})
	}
}

func TestTryToConnectInvalidMTUFallsBackToDefault(t *testing.T) {
	const vin = "5YJ3E1EA1KF000001"
	target := &ScanResult{
		Address:     "00:11:22:33:44:55",
		LocalName:   VehicleLocalName(vin),
		Connectable: true,
	}

	cases := []struct {
		name            string
		mtu             int
		mtuErr          error
		wantBlockLength int
	}{
		{name: "zero MTU", mtu: 0, wantBlockLength: ble.DefaultMTU - 3},
		{name: "negative MTU", mtu: -5, wantBlockLength: ble.DefaultMTU - 3},
		{name: "header-only MTU", mtu: 3, wantBlockLength: ble.DefaultMTU - 3},
		{name: "exchange error", mtuErr: errors.New("unsupported"), wantBlockLength: ble.DefaultMTU - 3},
		{name: "valid MTU", mtu: 247, wantBlockLength: 244},
		{name: "capped MTU", mtu: 4096, wantBlockLength: maxBLEMessageSize - 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newReadyMockClient()
			client.mtu = tc.mtu
			client.mtuErr = tc.mtuErr
			setMockDevice(t, &mockBLEDevice{dialClient: client})

			conn, retry, err := tryToConnect(context.Background(), vin, target)
			if err != nil || retry || conn == nil {
				t.Fatalf("tryToConnect() = (%v, %v, %v), want valid connection", conn, retry, err)
			}
			if conn.blockLength != tc.wantBlockLength {
				t.Fatalf("blockLength = %d, want %d", conn.blockLength, tc.wantBlockLength)
			}
			if err := conn.Send(context.Background(), []byte("hello")); err != nil {
				t.Fatalf("Send() failed: %v", err)
			}
			if len(client.writes) == 0 {
				t.Fatal("expected at least one characteristic write")
			}
		})
	}
}

func TestConnectionSendRejectsOversizedMessage(t *testing.T) {
	client := newReadyMockClient()
	conn := &Connection{
		client:      client,
		txChar:      &ble.Characteristic{UUID: toVehicleUUID},
		blockLength: 20,
	}

	maxPayload := bytes.Repeat([]byte{0x42}, maxBLEMessageSize)
	if err := conn.Send(context.Background(), maxPayload); err != nil {
		t.Fatalf("Send(maxBLEMessageSize) unexpected error: %v", err)
	}
	var reassembled []byte
	for _, chunk := range client.writes {
		reassembled = append(reassembled, chunk...)
	}
	if len(reassembled) != 2+maxBLEMessageSize || reassembled[0] != 0x04 || reassembled[1] != 0x00 {
		t.Fatalf("unexpected framed payload length=%d header=%x", len(reassembled), reassembled[:2])
	}

	client.writes = nil
	oversized := bytes.Repeat([]byte{0x42}, maxBLEMessageSize+1)
	if err := conn.Send(context.Background(), oversized); err == nil {
		t.Fatal("Send(maxBLEMessageSize+1) succeeded, want error")
	}
	if len(client.writes) != 0 {
		t.Fatalf("expected zero writes for oversized message, got %d", len(client.writes))
	}
}
