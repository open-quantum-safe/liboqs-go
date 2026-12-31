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
