package oqstests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// TestKeyEncapsulationDerand tests derandomized key generation and
// encapsulation for every enabled KEM: KEMs that support them must be
// deterministic and correct, and the others must reject them.
func TestKeyEncapsulationDerand(t *testing.T) {
	for _, kemName := range oqs.EnabledKEMs() {
		kemName := kemName
		t.Run(kemName, func(t *testing.T) {
			testKEMDerand(kemName, t)
		})
	}
}

func testKEMDerand(kemName string, t *testing.T) {
	var kem oqs.KeyEncapsulation
	defer kem.Clean()
	if err := kem.Init(kemName, nil); err != nil {
		t.Fatal(err)
	}
	details := kem.Details()

	// ML-KEM supports derandomization; guard against the tests below being
	// skipped silently if the seed lengths are not populated.
	if strings.HasPrefix(kemName, "ML-KEM-") &&
		(details.LengthKeypairSeed == 0 || details.LengthEncapsSeed == 0) {
		t.Fatalf("expected non-zero seed lengths, got keypair %d, encaps %d",
			details.LengthKeypairSeed, details.LengthEncapsSeed)
	}

	if details.LengthKeypairSeed == 0 {
		if _, err := kem.GenerateKeyPairDerand(nil); err == nil {
			t.Error("GenerateKeyPairDerand should have errored for a KEM without derandomized keypair generation")
		}
	} else {
		testKEMKeypairDerand(kemName, details, t)
	}

	if details.LengthEncapsSeed == 0 {
		if _, _, err := kem.EncapSecretDerand(nil, nil); err == nil {
			t.Error("EncapSecretDerand should have errored for a KEM without derandomized encapsulation")
		}
	} else {
		testKEMEncapsDerand(kemName, details, t)
	}
}

func testKEMKeypairDerand(kemName string, details oqs.KeyEncapsulationDetails, t *testing.T) {
	var kem1, kem2 oqs.KeyEncapsulation
	defer kem1.Clean()
	defer kem2.Clean()
	_ = kem1.Init(kemName, nil)
	_ = kem2.Init(kemName, nil)

	seed := oqs.RandomBytes(details.LengthKeypairSeed)
	pk1, err := kem1.GenerateKeyPairDerand(seed)
	if err != nil {
		t.Fatal(err)
	}
	pk2, err := kem2.GenerateKeyPairDerand(seed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pk1, pk2) {
		t.Error("same seed produced different public keys")
	}
	if !bytes.Equal(kem1.ExportSecretKey(), kem2.ExportSecretKey()) {
		t.Error("same seed produced different secret keys")
	}

	otherSeed := oqs.RandomBytes(details.LengthKeypairSeed)
	pk3, err := kem2.GenerateKeyPairDerand(otherSeed)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(pk1, pk3) {
		t.Error("different seeds produced the same public key")
	}

	// The derandomized key pair must work for encapsulation/decapsulation
	ciphertext, ssEncap, err := kem2.EncapSecret(pk1)
	if err != nil {
		t.Fatal(err)
	}
	ssDecap, err := kem1.DecapSecret(ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ssEncap, ssDecap) {
		t.Error("shared secrets do not coincide for a derandomized key pair")
	}

	for _, n := range []int{0, details.LengthKeypairSeed - 1, details.LengthKeypairSeed + 1} {
		if _, err := kem1.GenerateKeyPairDerand(make([]byte, n)); err == nil {
			t.Errorf("GenerateKeyPairDerand should have rejected a %d-byte seed", n)
		}
	}
}

func testKEMEncapsDerand(kemName string, details oqs.KeyEncapsulationDetails, t *testing.T) {
	var client, server oqs.KeyEncapsulation
	defer client.Clean()
	defer server.Clean()
	_ = client.Init(kemName, nil)
	_ = server.Init(kemName, nil)
	pk, err := client.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	seed := oqs.RandomBytes(details.LengthEncapsSeed)
	ct1, ss1, err := server.EncapSecretDerand(pk, seed)
	if err != nil {
		t.Fatal(err)
	}
	ct2, ss2, err := server.EncapSecretDerand(pk, seed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ct1, ct2) || !bytes.Equal(ss1, ss2) {
		t.Error("same seed produced different encapsulations")
	}
	ssDecap, err := client.DecapSecret(ct1)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ss1, ssDecap) {
		t.Error("shared secrets do not coincide for a derandomized encapsulation")
	}

	ct3, _, err := server.EncapSecretDerand(pk, oqs.RandomBytes(details.LengthEncapsSeed))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(ct1, ct3) {
		t.Error("different seeds produced the same ciphertext")
	}

	for _, n := range []int{0, details.LengthEncapsSeed - 1, details.LengthEncapsSeed + 1} {
		if _, _, err := server.EncapSecretDerand(pk, make([]byte, n)); err == nil {
			t.Errorf("EncapSecretDerand should have rejected a %d-byte seed", n)
		}
	}
	if _, _, err := server.EncapSecretDerand(pk[:len(pk)-1], seed); err == nil {
		t.Error("EncapSecretDerand should have rejected a short public key")
	}
}

// TestKeyEncapsulationDetailsString tests that the seed lengths are part of
// the pretty-printed KEM details.
func TestKeyEncapsulationDetailsString(t *testing.T) {
	kemName := "ML-KEM-768"
	if !oqs.IsKEMEnabled(kemName) {
		t.Skipf("%s is not enabled", kemName)
	}
	var kem oqs.KeyEncapsulation
	defer kem.Clean()
	_ = kem.Init(kemName, nil)
	s := kem.Details().String()
	for _, want := range []string{
		"Length keypair seed (bytes): 64",
		"Length encapsulation seed (bytes): 32",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("details string %q does not contain %q", s, want)
		}
	}
}
