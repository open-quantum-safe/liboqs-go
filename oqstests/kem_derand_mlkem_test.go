//go:build go1.24

package oqstests

import (
	"bytes"
	"crypto/mlkem"
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// TestKeyEncapsulationDerandMLKEMInterop cross-checks derandomized ML-KEM in
// liboqs against the Go standard library's crypto/mlkem (Go 1.24+), which
// derives key pairs from the same 64-byte d || z seed (FIPS 203).
func TestKeyEncapsulationDerandMLKEMInterop(t *testing.T) {
	t.Run("ML-KEM-768", func(t *testing.T) {
		testMLKEMInterop(t, "ML-KEM-768",
			func(seed []byte) (ekBytes []byte, encap func() ([]byte, []byte), decap func([]byte) ([]byte, error), err error) {
				dk, err := mlkem.NewDecapsulationKey768(seed)
				if err != nil {
					return nil, nil, nil, err
				}
				return dk.EncapsulationKey().Bytes(), dk.EncapsulationKey().Encapsulate, dk.Decapsulate, nil
			})
	})
	t.Run("ML-KEM-1024", func(t *testing.T) {
		testMLKEMInterop(t, "ML-KEM-1024",
			func(seed []byte) (ekBytes []byte, encap func() ([]byte, []byte), decap func([]byte) ([]byte, error), err error) {
				dk, err := mlkem.NewDecapsulationKey1024(seed)
				if err != nil {
					return nil, nil, nil, err
				}
				return dk.EncapsulationKey().Bytes(), dk.EncapsulationKey().Encapsulate, dk.Decapsulate, nil
			})
	})
}

// testMLKEMInterop checks that liboqs and crypto/mlkem derive the same public
// key from a seed, and that each side decapsulates the other's ciphertexts.
// newStdlib returns the standard library's encapsulation key bytes and its
// Encapsulate (shared key, ciphertext) and Decapsulate functions.
func testMLKEMInterop(t *testing.T, kemName string,
	newStdlib func(seed []byte) ([]byte, func() ([]byte, []byte), func([]byte) ([]byte, error), error),
) {
	if !oqs.IsKEMEnabled(kemName) {
		t.Skipf("%s is not enabled", kemName)
	}
	var kem oqs.KeyEncapsulation
	defer kem.Clean()
	if err := kem.Init(kemName, nil); err != nil {
		t.Fatal(err)
	}

	seed := oqs.RandomBytes(kem.Details().LengthKeypairSeed)
	pk, err := kem.GenerateKeyPairDerand(seed)
	if err != nil {
		t.Fatal(err)
	}
	stdlibPK, stdlibEncap, stdlibDecap, err := newStdlib(seed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pk, stdlibPK) {
		t.Fatal("liboqs and crypto/mlkem derived different public keys from the same seed")
	}

	// liboqs encapsulates, crypto/mlkem decapsulates
	ct, ss, err := kem.EncapSecretDerand(pk, oqs.RandomBytes(kem.Details().LengthEncapsSeed))
	if err != nil {
		t.Fatal(err)
	}
	stdlibSS, err := stdlibDecap(ct)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ss, stdlibSS) {
		t.Error("crypto/mlkem decapsulated a different shared secret than liboqs encapsulated")
	}

	// crypto/mlkem encapsulates, liboqs decapsulates
	stdlibSS, stdlibCT := stdlibEncap()
	ss, err = kem.DecapSecret(stdlibCT)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ss, stdlibSS) {
		t.Error("liboqs decapsulated a different shared secret than crypto/mlkem encapsulated")
	}
}
