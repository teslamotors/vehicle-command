package proxy_test

import (
	"context"
	"testing"

	"github.com/teslamotors/vehicle-command/pkg/proxy"
)

// The proxy converts these parameters to int32 before sending them to the car, so a value outside
// the range the car can mean has to be refused here. int32(1e10) is -2147483648, so forwarding it
// sends a charge limit or a current the caller never asked for.
func TestChargeLimitRejectsOutOfRangePercent(t *testing.T) {
	for _, percent := range []float64{-1, 101, 1e10} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_charge_limit", proxy.RequestParameters{"percent": percent}); err == nil {
			t.Errorf("set_charge_limit accepted percent=%v", percent)
		}
	}
	for _, percent := range []float64{0, 80, 100} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_charge_limit", proxy.RequestParameters{"percent": percent}); err != nil {
			t.Errorf("set_charge_limit rejected percent=%v: %v", percent, err)
		}
	}
}

func TestChargingAmpsRejectsNegativeAndOutOfRange(t *testing.T) {
	for _, amps := range []float64{-5, 1e10} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_charging_amps", proxy.RequestParameters{"charging_amps": amps}); err == nil {
			t.Errorf("set_charging_amps accepted amps=%v", amps)
		}
	}
	// The car's upper bound depends on the connected charger, so a large but representable value
	// is left to the car.
	for _, amps := range []float64{0, 48, 80} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_charging_amps", proxy.RequestParameters{"charging_amps": amps}); err != nil {
			t.Errorf("set_charging_amps rejected amps=%v: %v", amps, err)
		}
	}
}

func TestSeatHeaterRejectsFractionalOrUnknownSeat(t *testing.T) {
	for _, position := range []float64{2.9, -0.5, 1e10} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "remote_seat_heater_request", proxy.RequestParameters{"seat_position": position, "level": 2.0}); err == nil {
			t.Errorf("remote_seat_heater_request accepted seat_position=%v", position)
		}
	}
	for _, level := range []float64{-1, 4, 2.5, 1e10} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "remote_seat_heater_request", proxy.RequestParameters{"seat_position": 0.0, "level": level}); err == nil {
			t.Errorf("remote_seat_heater_request accepted level=%v", level)
		}
	}
	for _, level := range []float64{0, 1, 2, 3} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "remote_seat_heater_request", proxy.RequestParameters{"seat_position": 0.0, "level": level}); err != nil {
			t.Errorf("remote_seat_heater_request rejected level=%v: %v", level, err)
		}
	}
}

func TestClimateKeeperModeAndCopTempRejectValuesOutsideTheEnum(t *testing.T) {
	for _, mode := range []float64{-1, 4, 1.5} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_climate_keeper_mode", proxy.RequestParameters{"climate_keeper_mode": mode}); err == nil {
			t.Errorf("set_climate_keeper_mode accepted climate_keeper_mode=%v", mode)
		}
	}
	for _, level := range []float64{-1, 4, 2.5} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_cop_temp", proxy.RequestParameters{"cop_temp": level}); err == nil {
			t.Errorf("set_cop_temp accepted cop_temp=%v", level)
		}
	}
	for _, mode := range []float64{0, 1, 2, 3} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "set_climate_keeper_mode", proxy.RequestParameters{"climate_keeper_mode": mode}); err != nil {
			t.Errorf("set_climate_keeper_mode rejected climate_keeper_mode=%v: %v", mode, err)
		}
	}
}

func TestScheduleIdRejectsNegative(t *testing.T) {
	params := proxy.RequestParameters{
		"lat": 0.0, "lon": 0.0, "days_of_week": "MON", "id": -1.0,
		"start_enabled": true, "end_enabled": true, "enabled": true,
	}
	if _, err := proxy.ExtractCommandAction(context.Background(), "add_charge_schedule", params); err == nil {
		t.Error("add_charge_schedule accepted a negative id")
	}
	params["id"] = 0.0
	if _, err := proxy.ExtractCommandAction(context.Background(), "add_charge_schedule", params); err != nil {
		t.Errorf("add_charge_schedule rejected id=0: %v", err)
	}
}

func TestSeatCoolerRejectsFractionalOrUnknownValues(t *testing.T) {
	for _, position := range []float64{2.9, 5} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "remote_seat_cooler_request", proxy.RequestParameters{"seat_position": position, "seat_cooler_level": 2.0}); err == nil {
			t.Errorf("remote_seat_cooler_request accepted seat_position=%v", position)
		}
	}
	for _, level := range []float64{-1, 4, 2.5, 1e10} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "remote_seat_cooler_request", proxy.RequestParameters{"seat_position": 1.0, "seat_cooler_level": level}); err == nil {
			t.Errorf("remote_seat_cooler_request accepted seat_cooler_level=%v", level)
		}
	}
	for _, level := range []float64{0, 1, 2, 3} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "remote_seat_cooler_request", proxy.RequestParameters{"seat_position": 1.0, "seat_cooler_level": level}); err != nil {
			t.Errorf("remote_seat_cooler_request rejected seat_cooler_level=%v: %v", level, err)
		}
	}
}

func TestSoftwareUpdateRejectsAnOffsetThatIsNotASchedule(t *testing.T) {
	for _, offset := range []float64{-100, 1e10, 1.5} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "schedule_software_update", proxy.RequestParameters{"offset_sec": offset}); err == nil {
			t.Errorf("schedule_software_update accepted offset_sec=%v", offset)
		}
	}
	for _, offset := range []float64{0, 60} {
		if _, err := proxy.ExtractCommandAction(context.Background(), "schedule_software_update", proxy.RequestParameters{"offset_sec": offset}); err != nil {
			t.Errorf("schedule_software_update rejected offset_sec=%v: %v", offset, err)
		}
	}
}
