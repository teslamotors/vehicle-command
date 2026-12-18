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

func TestGetLatitude(t *testing.T) {
	type params struct {
		str   string
		lat   float32
		isErr bool
	}
	testCases := []params{
		{str: "0", lat: 0},
		{str: "37.3947", lat: 37.3947},
		{str: "-37.3947", lat: -37.3947},
		{str: "90", lat: 90},
		{str: "-90", lat: -90},
		{str: "91", isErr: true},
		{str: "-91", isErr: true},
		{str: "180", isErr: true},
		{str: "", isErr: true},
		{str: "north", isErr: true},
	}
	for _, test := range testCases {
		lat, err := GetLatitude(test.str)
		if (err != nil) != test.isErr {
			t.Errorf("latitude '%s' gave unexpected err = %s", test.str, err)
		} else if lat != test.lat {
			t.Errorf("GetLatitude('%s') = %f, expected %f", test.str, lat, test.lat)
		}
	}
}

func TestGetLongitude(t *testing.T) {
	type params struct {
		str   string
		long  float32
		isErr bool
	}
	testCases := []params{
		{str: "0", long: 0},
		{str: "-122.1503", long: -122.1503},
		{str: "180", long: 180},
		{str: "-180", long: -180},
		{str: "181", isErr: true},
		{str: "-181", isErr: true},
		{str: "", isErr: true},
		{str: "west", isErr: true},
	}
	for _, test := range testCases {
		long, err := GetLongitude(test.str)
		if (err != nil) != test.isErr {
			t.Errorf("longitude '%s' gave unexpected err = %s", test.str, err)
		} else if long != test.long {
			t.Errorf("GetLongitude('%s') = %f, expected %f", test.str, long, test.long)
		}
	}
}
