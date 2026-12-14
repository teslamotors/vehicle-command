package ble

import (
	"strings"

	tinygo "tinygo.org/x/bluetooth"
)

// IsAdapterError reports whether err came from the platform BLE stack
// refusing an operation for lack of permissions. CoreBluetooth reports those
// as "not permitted" errors inside its own descriptions.
func IsAdapterError(err error) bool {
	return strings.Contains(err.Error(), "not permitted")
}

// AdapterErrorHelpMessage returns instructions for granting the permissions
// the platform BLE stack needs.
func AdapterErrorHelpMessage(err error) string {
	return err.Error()
}

// newAdapter returns the default macOS adapter. macOS addresses every
// Bluetooth adapter through CoreBluetooth, so an adapter ID cannot be
// selected there.
func newAdapter(id *string) (*tinygo.Adapter, error) {
	if id != nil && *id != "" {
		return nil, ErrAdapterInvalidID
	}
	return tinygo.DefaultAdapter, nil
}

// parseAddress converts a scan result's address, the CoreBluetooth UUID of
// the peripheral, into a darwin address.
func parseAddress(s string) (tinygo.Address, error) {
	u, err := tinygo.ParseUUID(s)
	if err != nil {
		return tinygo.Address{}, err
	}
	return tinygo.Address{UUID: u}, nil
}
