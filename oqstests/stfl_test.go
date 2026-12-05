package oqstests

import (
	"bufio"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// stflVectors lists the stateful signature known-answer test files in
// testdata/sig_stfl and the liboqs algorithm each one belongs to.
var stflVectors = []struct {
	algName string
	file    string
}{
	{"XMSS-SHA2_10_256", "XMSS-SHA2_10_256.rsp"},
	{"XMSSMT-SHA2_20/2_256", "XMSSMT-SHA2_20-2_256.rsp"},
	{"LMS_SHA256_H5_W8", "LMS_SHA256_H5_W8.rsp"},
	{"LMS_SHA256_H5_W8_H5_W8", "LMS_SHA256_H5_W8_H5_W8.rsp"},
}

// readSTFLVector reads the public key, message and signature from a liboqs
// stateful signature KAT file ("key = hex" lines; the first of each is used).
func readSTFLVector(t *testing.T, file string) (publicKey, message, signature []byte) {
	f, err := os.Open(filepath.Join("testdata", "sig_stfl", file))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	fields := map[string][]byte{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), " = ")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if _, seen := fields[key]; seen || (key != "pk" && key != "msg" && key != "sm") {
			continue
		}
		b, err := hex.DecodeString(strings.Trim(strings.TrimSpace(value), `"`))
		if err != nil {
			t.Fatalf("%s: field %s: %v", file, key, err)
		}
		fields[key] = b
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"pk", "msg", "sm"} {
		if len(fields[key]) == 0 {
			t.Fatalf("%s: missing field %s", file, key)
		}
	}
	return fields["pk"], fields["msg"], fields["sm"]
}

// flipByte returns a copy of b with the byte at index i inverted.
func flipByte(b []byte, i int) []byte {
	c := append([]byte(nil), b...)
	c[i] ^= 0xFF
	return c
}

// TestStatefulSignatureKAT verifies the known-answer test vectors, and checks
// that tampered inputs are rejected.
func TestStatefulSignatureKAT(t *testing.T) {
	for _, v := range stflVectors {
		v := v
		t.Run(v.algName, func(t *testing.T) {
			if !oqs.IsStatefulSigEnabled(v.algName) {
				t.Skipf("%s is not enabled (build liboqs with -DOQS_ENABLE_SIG_STFL_XMSS=ON -DOQS_ENABLE_SIG_STFL_LMS=ON)", v.algName)
			}
			publicKey, message, signature := readSTFLVector(t, v.file)

			var verifier oqs.StatefulSignature
			defer verifier.Clean()
			if err := verifier.Init(v.algName); err != nil {
				t.Fatal(err)
			}
			details := verifier.Details()
			if details.LengthPublicKey != len(publicKey) {
				t.Errorf("LengthPublicKey = %d, vector has %d", details.LengthPublicKey, len(publicKey))
			}
			if details.LengthSignature != len(signature) {
				t.Errorf("LengthSignature = %d, vector has %d", details.LengthSignature, len(signature))
			}

			isValid, err := verifier.Verify(message, signature, publicKey)
			if err != nil || !isValid {
				t.Fatalf("valid signature rejected: isValid = %v, err = %v", isValid, err)
			}

			for name, tc := range map[string]struct{ msg, sig, pk []byte }{
				"tampered signature":  {message, flipByte(signature, len(signature)/2), publicKey},
				"tampered message":    {flipByte(message, 0), signature, publicKey},
				"tampered public key": {message, signature, flipByte(publicKey, len(publicKey)-1)},
			} {
				isValid, err := verifier.Verify(tc.msg, tc.sig, tc.pk)
				if err != nil {
					t.Errorf("%s: unexpected error %v", name, err)
				}
				if isValid {
					t.Errorf("%s: verification should have failed", name)
				}
			}

			for name, tc := range map[string]struct{ sig, pk []byte }{
				"short public key": {signature, publicKey[:len(publicKey)-1]},
				"short signature":  {signature[:len(signature)-1], publicKey},
				"long signature":   {append(append([]byte(nil), signature...), 0), publicKey},
				"empty signature":  {nil, publicKey},
			} {
				if isValid, err := verifier.Verify(message, tc.sig, tc.pk); err == nil || isValid {
					t.Errorf("%s: should have been rejected with an error", name)
				}
			}
		})
	}
}

// TestStatefulSignatureDetails checks the details of every enabled stateful
// signature algorithm.
func TestStatefulSignatureDetails(t *testing.T) {
	if len(oqs.EnabledStatefulSigs()) == 0 {
		t.Skip("no stateful signature algorithm is enabled")
	}
	for _, algName := range oqs.EnabledStatefulSigs() {
		var verifier oqs.StatefulSignature
		if err := verifier.Init(algName); err != nil {
			t.Errorf("%s: %v", algName, err)
			continue
		}
		details := verifier.Details()
		if details.Name != algName {
			t.Errorf("%s: Name = %q", algName, details.Name)
		}
		if !details.IsEUFCMA {
			t.Errorf("%s: XMSS and LMS are EUF-CMA", algName)
		}
		if details.LengthPublicKey <= 0 || details.LengthSignature <= 0 {
			t.Errorf("%s: invalid lengths %+v", algName, details)
		}
		if !strings.Contains(details.String(), "Name: "+algName) {
			t.Errorf("%s: details string %q does not contain the name", algName, details.String())
		}
		verifier.Clean()
	}
}

// TestStatefulSignatureLists checks the lists of supported and enabled
// stateful signature algorithms.
func TestStatefulSignatureLists(t *testing.T) {
	supported := oqs.SupportedStatefulSigs()
	if len(supported) != oqs.MaxNumberStatefulSigs() {
		t.Errorf("%d supported algorithms, MaxNumberStatefulSigs is %d", len(supported), oqs.MaxNumberStatefulSigs())
	}
	for i, algName := range supported {
		name, err := oqs.StatefulSigName(i)
		if err != nil || name != algName {
			t.Errorf("StatefulSigName(%d) = %q, %v; want %q", i, name, err, algName)
		}
		if !oqs.IsStatefulSigSupported(algName) {
			t.Errorf("%s: listed but IsStatefulSigSupported is false", algName)
		}
	}
	for _, algName := range oqs.EnabledStatefulSigs() {
		if !oqs.IsStatefulSigSupported(algName) || !oqs.IsStatefulSigEnabled(algName) {
			t.Errorf("%s: enabled but not reported as supported and enabled", algName)
		}
	}
	for _, id := range []int{-1, oqs.MaxNumberStatefulSigs()} {
		if _, err := oqs.StatefulSigName(id); err == nil {
			t.Errorf("StatefulSigName(%d) should have errored", id)
		}
	}
}

// TestUnsupportedStatefulSignature tests that an unsupported stateful
// signature, or using an uninitialized one, emits an error.
func TestUnsupportedStatefulSignature(t *testing.T) {
	var verifier oqs.StatefulSignature
	defer verifier.Clean()
	if err := verifier.Init("unsupported_stfl_sig"); err == nil {
		t.Error("unsupported stateful signature should have emitted an error")
	}
	if _, err := verifier.Verify([]byte("message"), []byte("signature"), []byte("public key")); err == nil {
		t.Error("Verify on an uninitialized stateful signature should have emitted an error")
	}
}
