package ble

import (
	"os"
	"strings"

	tinygo "tinygo.org/x/bluetooth"
)

// IsAdapterError reports whether err came from BlueZ refusing an operation
// for lack of permissions. tinygo-org/bluetooth talks to BlueZ over D-Bus, so
// the "operation not permitted" wording of the underlying call is preserved
// in the error text it returns.
func IsAdapterError(err error) bool {
	return strings.Contains(err.Error(), "operation not permitted")
}

// AdapterErrorHelpMessage returns instructions for granting the permissions
// BlueZ needs. The D-Bus setup itself no longer requires raw HCI access, but
// controlling an adapter without an active session still ends in a
// permission error.
func AdapterErrorHelpMessage(err error) string {
	return "Failed to initialize BLE adapter: \n\t" + err.Error() + "\n" +
		"Try again after granting this application CAP_NET_ADMIN or running with root:\n\n" +
		"\tsudo setcap 'cap_net_admin=eip' \"$(which " + os.Args[0] + ")\""
}

// newAdapter returns the adapter selected by id, or the default one when id
// is nil or empty. BlueZ adapter identifiers are hciX names; the adapter is
// enabled by initAdapter so every platform shares one enable path.
func newAdapter(id *string) (*tinygo.Adapter, error) {
	if id == nil || *id == "" {
		return tinygo.DefaultAdapter, nil
	}
	if !strings.HasPrefix(*id, "hci") {
		return nil, ErrAdapterInvalidID
	}
	return tinygo.NewAdapter(*id), nil
}

// parseAddress converts a scan result's address, a MAC string such as
// "AA:BB:CC:DD:EE:FF", into a BlueZ address.
func parseAddress(s string) (tinygo.Address, error) {
	mac, err := tinygo.ParseMAC(s)
	if err != nil {
		return tinygo.Address{}, err
	}
	return tinygo.Address{MACAddress: tinygo.MACAddress{MAC: mac}}, nil
}
