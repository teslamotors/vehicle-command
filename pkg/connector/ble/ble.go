// Package ble implements the vehicle.Connector interface using BLE.

package ble

import (
	"context"
	"crypto/sha1"
	"fmt"
	"sync"
	"time"

	"github.com/teslamotors/vehicle-command/internal/log"
	"github.com/teslamotors/vehicle-command/pkg/connector"
	"github.com/teslamotors/vehicle-command/pkg/protocol"
	tinygo "tinygo.org/x/bluetooth"
)

const (
	// maxBLEMessageSize is the largest message this client exchanges with the
	// vehicle, in bytes.
	maxBLEMessageSize = 1024

	// defaultATTMTU is the smallest ATT MTU the Bluetooth specification
	// allows: 23 bytes, of which 3 are the ATT header. It is the fallback
	// payload size when the vehicle does not report a negotiated MTU.
	defaultATTMTU = 23

	// bleTimeout bounds a connection attempt, mirroring the dialer timeout
	// the previous BLE library was configured with.
	bleTimeout = 20 * time.Second
)

var ErrAdapterInvalidID = protocol.NewError("the bluetooth adapter ID is invalid", false, false)
var ErrMaxConnectionsExceeded = protocol.NewError("the vehicle is already connected to the maximum number of BLE devices", false, false)

var (
	rxTimeout  = time.Second     // Timeout interval between receiving chunks of a mesasge
	maxLatency = 4 * time.Second // Max allowed error when syncing vehicle clock
)

var (
	vehicleServiceUUID = mustParseUUID("00000211-b2d1-43f0-9b88-960cebf8b91e")
	toVehicleUUID      = mustParseUUID("00000212-b2d1-43f0-9b88-960cebf8b91e")
	fromVehicleUUID    = mustParseUUID("00000213-b2d1-43f0-9b88-960cebf8b91e")
)

// mustParseUUID parses a 128-bit UUID at package initialization. The literals
// above are compile-time constants of this package, so a bad one panics
// immediately instead of failing at runtime.
func mustParseUUID(s string) tinygo.UUID {
	u, err := tinygo.ParseUUID(s)
	if err != nil {
		panic(fmt.Sprintf("ble: invalid UUID %q: %s", s, err))
	}
	return u
}

var (
	device *tinygo.Adapter
	mu     sync.Mutex
)

type Connection struct {
	vin         string
	inbox       chan []byte
	txChar      *tinygo.DeviceCharacteristic
	blockLength int
	rxChar      *tinygo.DeviceCharacteristic
	inputBuffer []byte
	vehicle     tinygo.Device
	lastRx      time.Time
	lock        sync.Mutex
}

func (c *Connection) PreferredAuthMethod() connector.AuthMethod {
	return connector.AuthMethodGCM
}

func (c *Connection) RetryInterval() time.Duration {
	return time.Second
}

func (c *Connection) Receive() <-chan []byte {
	return c.inbox
}

func (c *Connection) flush() bool {
	if len(c.inputBuffer) >= 2 {
		msgLength := 256*int(c.inputBuffer[0]) + int(c.inputBuffer[1])
		if msgLength > maxBLEMessageSize {
			c.inputBuffer = []byte{}
			return false
		}
		if len(c.inputBuffer) >= 2+msgLength {
			buffer := c.inputBuffer[2 : 2+msgLength]
			log.Debug("RX: %02x", buffer)
			c.inputBuffer = c.inputBuffer[2+msgLength:]
			select {
			case c.inbox <- buffer:
			default:
				return false
			}
			return true
		}
	}
	return false
}

func (c *Connection) Close() {
	// Stop notifications first so the vehicle stops writing to the RX
	// characteristic, then drop the link.
	if c.rxChar != nil {
		_ = c.rxChar.EnableNotifications(nil)
	}
	_ = c.vehicle.Disconnect()
}

func (c *Connection) AllowedLatency() time.Duration {
	return maxLatency
}

func (c *Connection) rx(p []byte) {
	if time.Since(c.lastRx) > rxTimeout {
		c.inputBuffer = []byte{}
	}
	c.lastRx = time.Now()
	c.inputBuffer = append(c.inputBuffer, p...)
	for c.flush() {
	}
}

func (c *Connection) Send(_ context.Context, buffer []byte) error {
	c.lock.Lock()
	defer c.lock.Unlock()

	var out []byte
	log.Debug("TX: %02x", buffer)
	out = append(out, uint8(len(buffer)>>8), uint8(len(buffer)))
	out = append(out, buffer...)
	blockLength := c.blockLength
	for len(out) > 0 {
		if blockLength > len(out) {
			blockLength = len(out)
		}
		if _, err := c.txChar.Write(out[:blockLength]); err != nil {
			return err
		}
		out = out[blockLength:]
	}
	return nil
}

func (c *Connection) VIN() string {
	return c.vin
}

// blockLengthForMTU returns how many bytes of payload fit in one write:
// the negotiated ATT MTU minus the 3-byte ATT header, capped by the largest
// message this protocol exchanges. Callers fall back to defaultATTMTU when
// the stack cannot report the MTU.
func blockLengthForMTU(mtu int) int {
	if mtu <= 0 {
		mtu = defaultATTMTU
	}
	return min(mtu, maxBLEMessageSize) - 3
}

func VehicleLocalName(vin string) string {
	vinBytes := []byte(vin)
	digest := sha1.Sum(vinBytes)
	return fmt.Sprintf("S%02xC", digest[:8])
}

// InitAdapterWithID initializes the BLE adapter with the given ID.
// Currently this is only supported on Linux. It is not necessary to
// call this function if using the default adapter, but if not, it
// must be called before making any other BLE calls.
// Linux:
//   - id is in the form "hciX" where X is the number of the adapter.
func InitAdapterWithID(id string) error {
	mu.Lock()
	defer mu.Unlock()
	return initAdapter(&id)
}

// CloseAdapter unsets the BLE adapter so that a new one can be created
// on the next call to InitAdapter. This does not disconnect any existing
// connections or stop any ongoing scans and must be done separately.
func CloseAdapter() error {
	mu.Lock()
	defer mu.Unlock()
	if device != nil {
		if err := device.Reset(); err != nil {
			return fmt.Errorf("ble: failed to stop device: %s", err)
		}
		device = nil
		log.Debug("Closed BLE adapter")
	}
	return nil
}

func initAdapter(id *string) error {
	var err error
	// We don't want concurrent calls to NewConnection that would defeat
	// the point of reusing the existing BLE device. Note that this is not
	// an issue on MacOS, but multiple calls to newAdapter() on Linux leads
	// to failures.
	if device != nil {
		log.Debug("Reusing existing BLE device")
	} else {
		log.Debug("Creating new BLE adapter")
		device, err = newAdapter(id)
		if err != nil {
			return fmt.Errorf("ble: failed to enable device: %s", err)
		}
		if err = device.Enable(); err != nil {
			device = nil
			return fmt.Errorf("ble: failed to enable device: %s", err)
		}
	}
	return nil
}

type ScanResult struct {
	Address     string
	LocalName   string
	RSSI        int16
	Connectable bool
}

func advertisementToScanResult(a *tinygo.ScanResult) *ScanResult {
	// The advertisement payload is only valid inside the scan callback, so
	// every field is copied out before returning.
	return &ScanResult{
		Address:   a.Address.String(),
		LocalName: a.LocalName(),
		RSSI:      a.RSSI,
		// BlueZ reports properties instead of advertisement flags, and
		// tinygo-org/bluetooth exposes no connectable bit. Connecting to a
		// non-connectable peripheral fails cleanly instead.
		Connectable: true,
	}
}

func ScanVehicleBeacon(ctx context.Context, vin string) (*ScanResult, error) {
	mu.Lock()
	defer mu.Unlock()

	if err := initAdapter(nil); err != nil {
		return nil, err
	}

	a, err := scanVehicleBeacon(ctx, VehicleLocalName(vin))
	if err != nil {
		return nil, fmt.Errorf("ble: failed to scan for %s: %s", vin, err)
	}
	return a, nil
}

func scanVehicleBeacon(ctx context.Context, localName string) (*ScanResult, error) {
	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()

	ch := make(chan *ScanResult, 1)
	scanDone := make(chan error, 1)

	// Adapter.Scan blocks until StopScan is called on every platform, so it
	// runs on its own goroutine: this one waits for a match, a scan error or
	// the caller's context, whichever comes first.
	go func() {
		fn := func(_ *tinygo.Adapter, a tinygo.ScanResult) {
			if a.LocalName() != localName {
				return
			}
			select {
			case ch <- advertisementToScanResult(&a):
				cancel() // Notify the wait below that we found a match.
			default:
				// Another callback already delivered a match.
			}
		}
		scanDone <- device.Scan(fn)
	}()

	select {
	case result := <-ch:
		// Best effort: the scan goroutine ends once the scan stops.
		_ = device.StopScan()
		<-scanDone
		return result, nil
	case err := <-scanDone:
		// The scan ended without a match: either it was interrupted or the
		// adapter refused to scan. Report the underlying error.
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("scan stopped before finding %s", localName)
	case <-ctx2.Done():
		_ = device.StopScan()
		<-scanDone
		// If ctx rather than ctx2 was canceled, we'll pick that error up
		// from the caller's own select below.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, ctx2.Err()
	}
}

func NewConnection(ctx context.Context, vin string) (*Connection, error) {
	return NewConnectionFromScanResult(ctx, vin, nil)
}

// NewConnectionFromScanResult creates a new BLE connection to the given target.
// If target is nil, the vehicle will be scanned for.
func NewConnectionFromScanResult(ctx context.Context, vin string, target *ScanResult) (*Connection, error) {
	var lastError error
	for {
		conn, retry, err := tryToConnect(ctx, vin, target)
		if err == nil {
			return conn, nil
		}
		if !retry || IsAdapterError(err) {
			return nil, err
		}
		log.Warning("BLE connection attempt failed: %s", err)
		if err := ctx.Err(); err != nil {
			if lastError != nil {
				return nil, lastError
			}
			return nil, err
		}
		lastError = err
	}
}

func tryToConnect(ctx context.Context, vin string, target *ScanResult) (*Connection, bool, error) {
	var err error
	mu.Lock()
	defer mu.Unlock()

	if err = initAdapter(nil); err != nil {
		return nil, false, err
	}

	localName := VehicleLocalName(vin)

	if target == nil {
		target, err = scanVehicleBeacon(ctx, localName)
		if err != nil {
			return nil, true, fmt.Errorf("ble: failed to scan for %s: %s", vin, err)
		}
	}

	if target.LocalName != localName {
		return nil, false, fmt.Errorf("ble: beacon with unexpected local name: '%s'", target.LocalName)
	}

	if !target.Connectable {
		return nil, false, ErrMaxConnectionsExceeded
	}

	log.Debug("Dialing to %s (%s)...", target.Address, localName)

	addr, err := parseAddress(target.Address)
	if err != nil {
		return nil, false, fmt.Errorf("ble: invalid vehicle address %q: %s", target.Address, err)
	}

	vehicle, err := device.Connect(addr, tinygo.ConnectionParams{
		ConnectionTimeout: tinygo.NewDuration(bleTimeout),
	})
	if err != nil {
		return nil, true, fmt.Errorf("ble: failed to dial for %s (%s): %s", vin, localName, err)
	}

	log.Debug("Discovering services %s...", target.Address)
	services, err := vehicle.DiscoverServices([]tinygo.UUID{vehicleServiceUUID})
	if err != nil {
		return nil, true, fmt.Errorf("ble: failed to enumerate device services: %s", err)
	}
	if len(services) == 0 {
		return nil, true, fmt.Errorf("ble: failed to discover service")
	}

	characteristics, err := services[0].DiscoverCharacteristics([]tinygo.UUID{toVehicleUUID, fromVehicleUUID})
	if err != nil {
		return nil, true, fmt.Errorf("ble: failed to discover service characteristics: %s", err)
	}

	conn := Connection{
		vin:     vin,
		vehicle: vehicle,
		inbox:   make(chan []byte, 5),
	}
	for i := range characteristics {
		characteristic := characteristics[i]
		switch characteristic.UUID() {
		case toVehicleUUID:
			conn.txChar = &characteristic
		case fromVehicleUUID:
			conn.rxChar = &characteristic
		}
	}
	if conn.txChar == nil || conn.rxChar == nil {
		return nil, true, fmt.Errorf("ble: failed to find required characteristics")
	}
	if err := conn.rxChar.EnableNotifications(conn.rx); err != nil {
		return nil, true, fmt.Errorf("ble: failed to subscribe to RX: %s", err)
	}

	txMtu, err := conn.txChar.GetMTU()
	if err != nil {
		log.Warning("ble: failed to read MTU: %s", err)
		conn.blockLength = blockLengthForMTU(0) // Fallback to default MTU size
	} else {
		conn.blockLength = blockLengthForMTU(int(txMtu))
		log.Debug("MTU size: %d", txMtu)
	}

	log.Info("Connected to vehicle BLE")
	return &conn, false, nil
}
