package vehicle

import (
	"testing"

	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/vcsec"
)

// The closure actions reach the vehicle as a ClosureMoveRequest with one field
// per closure. Getting the field wrong moves the wrong part of the car, so the
// mapping is worth pinning down.
func TestClosureMoveRequest(t *testing.T) {
	cases := []struct {
		name    string
		closure Closure
		action  vcsec.ClosureMoveType_E
		check   func(vcsec.ClosureMoveRequest) vcsec.ClosureMoveType_E
	}{
		{
			name:    "open the trunk",
			closure: ClosureTrunk,
			action:  vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_OPEN,
			check:   func(r vcsec.ClosureMoveRequest) vcsec.ClosureMoveType_E { return r.RearTrunk },
		},
		{
			name:    "move the trunk",
			closure: ClosureTrunk,
			action:  vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_MOVE,
			check:   func(r vcsec.ClosureMoveRequest) vcsec.ClosureMoveType_E { return r.RearTrunk },
		},
		{
			name:    "open the frunk",
			closure: ClosureFrunk,
			action:  vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_MOVE,
			check:   func(r vcsec.ClosureMoveRequest) vcsec.ClosureMoveType_E { return r.FrontTrunk },
		},
		{
			name:    "close the tonneau",
			closure: ClosureTonneau,
			action:  vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_CLOSE,
			check:   func(r vcsec.ClosureMoveRequest) vcsec.ClosureMoveType_E { return r.Tonneau },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := closureMoveRequest(tc.action, tc.closure)
			if got := tc.check(request); got != tc.action {
				t.Fatalf("action in request = %s, want %s", got, tc.action)
			}
		})
	}
}

// A trunk request must not carry an action on another closure, or the car would
// move something the caller did not ask for.
func TestClosureMoveRequestTouchesOneField(t *testing.T) {
	request := closureMoveRequest(vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_OPEN, ClosureTrunk)
	if request.FrontTrunk != vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_NONE {
		t.Errorf("front trunk = %s, want NONE", request.FrontTrunk)
	}
	if request.Tonneau != vcsec.ClosureMoveType_E_CLOSURE_MOVE_TYPE_NONE {
		t.Errorf("tonneau = %s, want NONE", request.Tonneau)
	}
}
