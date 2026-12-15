package main

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestMinutesAfterMidnight(t *testing.T) {
	type params struct {
		str     string
		minutes int32
		err     error
	}
	testCases := []params{
		{str: "3:03", minutes: 183},
		{str: "0:00", minutes: 0},
		{str: "", err: ErrInvalidTime},
		{str: "3:", err: ErrInvalidTime},
		{str: ":40", err: ErrInvalidTime},
		{str: "3:40pm", err: ErrInvalidTime},
		{str: "25:40", err: ErrInvalidTime},
		{str: "23:40", minutes: 23*60 + 40},
		{str: "23:60", err: ErrInvalidTime},
		{str: "23:-01", err: ErrInvalidTime},
		{str: "24:00", err: ErrInvalidTime},
		{str: "-2:00", err: ErrInvalidTime},
	}
	for _, test := range testCases {
		minutes, err := MinutesAfterMidnight(test.str)
		if !errors.Is(err, test.err) {
			t.Errorf("expected '%s' to result in error %s, but got %s", test.str, test.err, err)
		} else if test.minutes != minutes {
			t.Errorf("expected MinutesAfterMidnight('%s') = %d, but got %d", test.str, test.minutes, minutes)
		}
	}
}

func TestGetDays(t *testing.T) {
	type params struct {
		str   string
		mask  int32
		isErr bool
	}
	testCases := []params{
		{str: "SUN", mask: 1},
		{str: "SUN, WED", mask: 1 + 8},
		{str: "SUN, WEDnesday", mask: 1 + 8},
		{str: "sUN,wEd", mask: 1 + 8},
		{str: "all", mask: 127},
		{str: "sun,all", mask: 127},
		{str: "mon,tues,wed,thurs", mask: 2 + 4 + 8 + 16},
		{str: "marketday", isErr: true},
		{str: "sun mon", isErr: true},
	}
	for _, test := range testCases {
		mask, err := GetDays(test.str)
		if (err != nil) != test.isErr {
			t.Errorf("day string '%s' gave unexpected err = %s", test.str, err)
		} else if mask != test.mask {
			t.Errorf("day string '%s' gave mask %s instead of %s", test.str, strconv.FormatInt(int64(mask), 2), strconv.FormatInt(int64(test.mask), 2))
		}
	}
}

func TestGetLatitudeAndLongitude(t *testing.T) {
	type params struct {
		str     string
		degrees float32
		isErr   bool
	}
	commonCases := []params{
		{str: "0", degrees: 0},
		{str: "37.4", degrees: 37.4},
		{str: "-12.15", degrees: -12.15},
		{str: "", isErr: true},
		{str: "north", isErr: true},
		{str: "NaN", isErr: true},
		{str: "Inf", isErr: true},
		{str: "-Inf", isErr: true},
	}
	latitudeCases := []params{
		{str: "90", degrees: 90},
		{str: "-90", degrees: -90},
		{str: "90.5", isErr: true},
		{str: "-91", isErr: true},
		{str: "180", isErr: true},
	}
	longitudeCases := []params{
		{str: "-122.15", degrees: -122.15},
		{str: "180", degrees: 180},
		{str: "-180", degrees: -180},
		{str: "180.5", isErr: true},
		{str: "-181", isErr: true},
	}

	check := func(name string, parse func(string) (float32, error), testCases []params) {
		for _, test := range testCases {
			degrees, err := parse(test.str)
			if (err != nil) != test.isErr {
				t.Errorf("%s '%s' gave unexpected err = %v", name, test.str, err)
			} else if degrees != test.degrees {
				t.Errorf("%s '%s' gave %f instead of %f", name, test.str, degrees, test.degrees)
			}
		}
	}
	check("latitude", GetLatitude, append(latitudeCases, commonCases...))
	check("longitude", GetLongitude, append(longitudeCases, commonCases...))
}

func TestGetCelsius(t *testing.T) {
	type params struct {
		str     string
		celsius float32
		isErr   bool
	}
	testCases := []params{
		{str: "22", celsius: 22},
		{str: "21.5", celsius: 21.5},
		{str: "22C", celsius: 22},
		{str: "22c", celsius: 22},
		{str: "72F", celsius: 22.2222},
		{str: "50f", celsius: 10},
		{str: "22K", isErr: true},
		{str: "", isErr: true},
		{str: "warm", isErr: true},
	}
	for _, test := range testCases {
		celsius, err := GetCelsius(test.str)
		if (err != nil) != test.isErr {
			t.Errorf("temperature '%s' gave unexpected err = %s", test.str, err)
		} else if math.Abs(float64(celsius-test.celsius)) > 1e-4 {
			t.Errorf("temperature '%s' gave %f instead of %f", test.str, celsius, test.celsius)
		}
	}
}
