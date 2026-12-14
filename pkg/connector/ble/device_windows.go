package ble

import (
	"strings"

	tinygo "tinygo.org/x/bluetooth"
)

// IsAdapterError reports whether err came from the platform BLE stack
// refusing an operation for lack of permissions.
func IsAdapterError(err error) bool {
	return strings.Contains(err.Error(), "operation not permitted")
}

// AdapterErrorHelpMessage returns instructions for granting the permissions
// the platform BLE stack needs.
func AdapterErrorHelpMessage(err error) string {
	return err.Error()
}

// newAdapter returns the default Windows adapter.
func newAdapter(id *string) (*tinygo.Adapter, error) {
	if id != nil && *id != "" {
		return nil, ErrAdapterInvalidID
	}
	return tinygo.DefaultAdapter, nil
}

// parseAddress converts a scan result's address, a MAC string such as
// "AA:BB:CC:DD:EE:FF", into a Windows address.
func parseAddress(s string) (tinygo.Address, error) {
	mac, err := tinygo.ParseMAC(s)
	if err != nil {
		return tinygo.Address{}, err
	}
	return tinygo.Address{MACAddress: tinygo.MACAddress{MAC: mac}}, nil
}
