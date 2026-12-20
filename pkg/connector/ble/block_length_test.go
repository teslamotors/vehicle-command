package ble

import (
	"testing"

	"github.com/go-ble/ble"
)

// A write carries the negotiated MTU less three bytes of header. The attribute protocol's minimum
// MTU is ble.DefaultMTU, so a peer that reports less has not negotiated anything usable: a block
// length of zero makes Send write empty slices forever, and a negative one panics on the slice.
func TestBlockLengthNeverFallsBelowAUsableWrite(t *testing.T) {
	for _, mtu := range []int{0, 1, 2, 3, 4, ble.DefaultMTU - 1} {
		if got := blockLengthForMTU(mtu); got <= 0 {
			t.Errorf("blockLengthForMTU(%d) = %d, which is not a writable block", mtu, got)
		}
	}
	if got := blockLengthForMTU(ble.DefaultMTU); got != ble.DefaultMTU-3 {
		t.Errorf("blockLengthForMTU(%d) = %d, want %d", ble.DefaultMTU, got, ble.DefaultMTU-3)
	}
	if got := blockLengthForMTU(185); got != 182 {
		t.Errorf("blockLengthForMTU(185) = %d, want 182", got)
	}
}
