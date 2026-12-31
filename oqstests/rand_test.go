package oqstests

import (
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// TestRandomBytesEmpty tests that the randomness and memory helpers accept
// empty slices.
func TestRandomBytesEmpty(t *testing.T) {
	if got := oqs.RandomBytes(0); len(got) != 0 {
		t.Errorf("RandomBytes(0) returned %d bytes, want 0", len(got))
	}
	oqs.RandomBytesInPlace(nil, 0)
	oqs.RandomBytesInPlace([]byte{}, 16)
	oqs.MemCleanse(nil)
	oqs.MemCleanse([]byte{})
}

// TestMemCleanse tests that MemCleanse zeroes the whole slice.
func TestMemCleanse(t *testing.T) {
	v := []byte{1, 2, 3, 4}
	oqs.MemCleanse(v)
	for i, b := range v {
		if b != 0 {
			t.Errorf("MemCleanse left v[%d] = %d", i, b)
		}
	}
}

// TestRandomBytesInPlaceNegativeLength tests that a negative length reads no
// bytes instead of being converted to a huge size_t.
func TestRandomBytesInPlaceNegativeLength(t *testing.T) {
	v := []byte{1, 2, 3, 4}
	oqs.RandomBytesInPlace(v, -1)
	for i, b := range v {
		if b != byte(i+1) {
			t.Errorf("RandomBytesInPlace(v, -1) changed v[%d] to %d", i, b)
		}
	}
}
