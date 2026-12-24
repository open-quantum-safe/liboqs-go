package oqstests

import (
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

func BenchmarkMLKEM768(b *testing.B) {
	var kem oqs.KeyEncapsulation
	defer kem.Clean()
	if err := kem.Init("ML-KEM-768", nil); err != nil {
		b.Fatal(err)
	}
	pub, err := kem.GenerateKeyPair()
	if err != nil {
		b.Fatal(err)
	}
	ct, _, err := kem.EncapSecret(pub)
	if err != nil {
		b.Fatal(err)
	}

	b.Run("KeyGen", func(b *testing.B) {
		// separate instance, so the key used by Decap isn't replaced
		var k oqs.KeyEncapsulation
		defer k.Clean()
		if err := k.Init("ML-KEM-768", nil); err != nil {
			b.Fatal(err)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := k.GenerateKeyPair(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Encap", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, _, err := kem.EncapSecret(pub); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Decap", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := kem.DecapSecret(ct); err != nil {
				b.Fatal(err)
			}
		}
	})
}
func BenchmarkMLDSA44(b *testing.B) {
	var signer oqs.Signature
	defer signer.Clean()
	if err := signer.Init("ML-DSA-44", nil); err != nil {
		b.Fatal(err)
	}
	pub, err := signer.GenerateKeyPair()
	if err != nil {
		b.Fatal(err)
	}
	msg := []byte("benchmark message")
	sig, err := signer.Sign(msg)
	if err != nil {
		b.Fatal(err)
	}

	b.Run("KeyGen", func(b *testing.B) {
		var s oqs.Signature
		defer s.Clean()
		if err := s.Init("ML-DSA-44", nil); err != nil {
			b.Fatal(err)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := s.GenerateKeyPair(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Sign", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := signer.Sign(msg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Verify", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			ok, err := signer.Verify(msg, sig, pub)
			if err != nil || !ok {
				b.Fatal("verification failed", err)
			}
		}
	})
}
