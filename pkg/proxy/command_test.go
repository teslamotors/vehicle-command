package proxy_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/teslamotors/vehicle-command/pkg/connector/inet"
	"github.com/teslamotors/vehicle-command/pkg/protocol"
	"github.com/teslamotors/vehicle-command/pkg/proxy"
	"github.com/teslamotors/vehicle-command/pkg/vehicle"
)

func TestExtractCommandAction(t *testing.T) {
	ctx := context.Background()
	params := proxy.RequestParameters{
		"volume":        5.0,
		"on":            true,
		"seat_position": 0,
		"level":         2.0,
		// Add more test cases for different commands and parameters
	}

	tests := []struct {
		command      string
		params       proxy.RequestParameters
		expectedFunc func(*vehicle.Vehicle) error
		expected     error
	}{
		{"adjust_volume", params, func(v *vehicle.Vehicle) error { return v.SetVolume(ctx, 0.0) }, nil},
		{"adjust_volume", nil, nil, &protocol.NominalError{Details: fmt.Errorf("missing volume param")}},
		{"remote_boombox", params, nil, proxy.ErrCommandNotImplemented},
		{"invalid_command", params, nil, &inet.HTTPError{Code: http.StatusBadRequest, Message: "{\"response\":null,\"error\":\"invalid_command\",\"error_description\":\"\"}"}},
	}

	for _, test := range tests {
		action, err := proxy.ExtractCommandAction(ctx, test.command, test.params)

		if errors.Is(err, test.expected) {
			if test.expected != nil && action != nil {

				t.Errorf("Expected error %#v but got action %p for command %#v", test.expected, action, test.command)
			}
		} else if err != nil && err.Error() != test.expected.Error() {
			t.Errorf("Unexpected error for command %s: %v", test.command, err)
		}
	}
}

func TestExtractCommandActionSeatPosition(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		command string
		params  proxy.RequestParameters
		isErr   bool
	}{
		{"remote_seat_cooler_request", proxy.RequestParameters{"seat_position": 1.0, "seat_cooler_level": 1.0}, false},
		{"remote_seat_cooler_request", proxy.RequestParameters{"seat_position": 2.0, "seat_cooler_level": 1.0}, false},
		{"remote_seat_cooler_request", proxy.RequestParameters{"seat_position": 0.0, "seat_cooler_level": 1.0}, true},
		{"remote_seat_cooler_request", proxy.RequestParameters{"seat_position": 3.0, "seat_cooler_level": 1.0}, true},
		{"remote_seat_cooler_request", proxy.RequestParameters{"seat_position": -1.0, "seat_cooler_level": 1.0}, true},
		{"remote_auto_seat_climate_request", proxy.RequestParameters{"auto_seat_position": 1.0, "auto_climate_on": true}, false},
		{"remote_auto_seat_climate_request", proxy.RequestParameters{"auto_seat_position": 2.0, "auto_climate_on": true}, false},
		{"remote_auto_seat_climate_request", proxy.RequestParameters{"auto_seat_position": 0.0, "auto_climate_on": true}, true},
		{"remote_auto_seat_climate_request", proxy.RequestParameters{"auto_seat_position": 3.0, "auto_climate_on": true}, true},
	}

	for _, test := range tests {
		action, err := proxy.ExtractCommandAction(ctx, test.command, test.params)
		if !test.isErr {
			if err != nil || action == nil {
				t.Errorf("%s with %v: expected an action, got err = %v", test.command, test.params, err)
			}
			continue
		}
		// An unknown seat must be rejected before the proxy contacts the vehicle.
		if action != nil {
			t.Errorf("%s with %v: expected an error, got an action", test.command, test.params)
		}
		if !protocol.IsNominalError(err) {
			t.Errorf("%s with %v: expected a nominal error, got %v", test.command, test.params, err)
		}
	}
}
