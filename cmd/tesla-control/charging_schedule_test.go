package main

import (
	"context"
	"testing"
)

// charging-schedule names a time of day in minutes after midnight. A value outside 0-1439 used to
// reach the vehicle as whatever the duration multiplication and the int32 conversion produced.
//
// The handler is exercised with a nil vehicle: an argument that is rejected has to be rejected
// before the vehicle is touched, so a returned error proves the check ran. A valid argument reaches
// the vehicle call, which panics on a nil vehicle; that panic is what the valid cases assert.
func TestChargingScheduleRejectsTimesThatDoNotExist(t *testing.T) {
	handler := commands["charging-schedule"].handler
	for _, mins := range []string{"-1", "1440", "100000", "4294967376"} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("charging-schedule %s reached the vehicle call instead of rejecting the argument", mins)
				}
			}()
			if err := handler(context.Background(), nil, nil, map[string]string{"MINS": mins}); err == nil {
				t.Errorf("charging-schedule accepted MINS=%s", mins)
			}
		}()
	}
	for _, mins := range []string{"0", "120", "1439"} {
		func() {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("charging-schedule rejected MINS=%s, which is a valid time of day", mins)
				}
			}()
			_ = handler(context.Background(), nil, nil, map[string]string{"MINS": mins})
		}()
	}
}
