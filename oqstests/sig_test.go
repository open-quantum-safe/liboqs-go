package oqstests

import (
	"log"
	"runtime"
	"sync"
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// disabledSigPatterns lists sigs for which unit testing is disabled
var disabledSigPatterns []string

// noThreadSigPatterns lists sigs that have issues running in a separate thread
var noThreadSigPatterns []string

// wgSigCorrectness groups goroutines and blocks the caller until all goroutines finish.
var wgSigCorrectness sync.WaitGroup

// wgSigWrongSignature groups goroutines and blocks the caller until all goroutines finish.
var wgSigWrongSignature sync.WaitGroup

// wgSigWrongPublicKey groups goroutines and blocks the caller until all goroutines finish.
var wgSigWrongPublicKey sync.WaitGroup

// testSigCorrectness tests a specific signature.
func testSigCorrectness(sigName string, msg []byte, threading bool, t *testing.T) {
	log.Println("Correctness - ", sigName) // thread-safe
	if threading == true {
		defer wgSigCorrectness.Done()
	}
	var signer, verifier oqs.Signature
	defer signer.Clean()
	defer verifier.Clean()
	// Ignore potential errors everywhere
	_ = signer.Init(sigName, nil)
	_ = verifier.Init(sigName, nil)
	pubKey, _ := signer.GenerateKeyPair()
	m := sigMessage(sigName, msg)
	signature, _ := signer.Sign(m)
	isValid, _ := verifier.Verify(m, signature, pubKey)
	if !isValid {
		// t.Errorf is thread-safe
		t.Errorf("%s: signature verification failed", sigName)
	}
}

// testSigCorrectnessWithCtxStr tests a specific signature with context string.
func testSigCorrectnessWithCtxStr(sigName string, msg []byte, threading bool, t *testing.T) {
	if threading == true {
		defer wgSigCorrectness.Done()
	}
	var signer, verifier oqs.Signature
	defer signer.Clean()
	defer verifier.Clean()

	// Ignore potential errors everywhere
	_ = signer.Init(sigName, nil)
	if !signer.Details().SigWithCtxSupport {
		return
	}

	log.Println("Correctness with context string - ", sigName) // thread-safe
	// Ignore potential errors everywhere
	_ = verifier.Init(sigName, nil)
	pubKey, _ := signer.GenerateKeyPair()
	m := sigMessage(sigName, msg)
	context := []byte("liboqs-go context string")
	signature, _ := signer.SignWithCtxStr(m, context)
	isValid, _ := verifier.VerifyWithCtxStr(m, signature, context, pubKey)
	if !isValid {
		// t.Errorf is thread-safe
		t.Errorf("%s: signature verification with context string failed", sigName)
	}
	isValid, _ = verifier.VerifyWithCtxStr(m, signature, []byte("wrong context"), pubKey)
	if isValid {
		t.Errorf("%s: signature verification with wrong context string should have failed", sigName)
	}
	// Empty context exercises the nil-pointer path in the C calls
	signature, _ = signer.SignWithCtxStr(m, nil)
	isValid, _ = verifier.VerifyWithCtxStr(m, signature, nil, pubKey)
	if !isValid {
		t.Errorf("%s: signature verification with empty context string failed", sigName)
	}
}

// testSigWrongSignature tests the wrong signature regime of a specific signature.
func testSigWrongSignature(sigName string, msg []byte, threading bool, t *testing.T) {
	log.Println("Wrong signature - ", sigName) // thread-safe
	if threading == true {
		defer wgSigWrongSignature.Done()
	}
	var signer, verifier oqs.Signature
	defer signer.Clean()
	defer verifier.Clean()
	// Ignore potential errors everywhere
	_ = signer.Init(sigName, nil)
	_ = verifier.Init(sigName, nil)
	pubKey, _ := signer.GenerateKeyPair()
	m := sigMessage(sigName, msg)
	signature, _ := signer.Sign(m)
	wrongSignature := oqs.RandomBytes(len(signature))
	isValid, _ := verifier.Verify(m, wrongSignature, pubKey)
	if isValid {
		// t.Errorf is thread-safe
		t.Errorf("%s: signature verification should have failed", sigName)
	}
}

// testSigWrongPublicKey tests the wrong public key regime of a specific signature.
func testSigWrongPublicKey(sigName string, msg []byte, threading bool, t *testing.T) {
	log.Println("Wrong public key - ", sigName) // thread-safe
	if threading == true {
		defer wgSigWrongPublicKey.Done()
	}
	var signer, verifier oqs.Signature
	defer signer.Clean()
	defer verifier.Clean()
	// Ignore potential errors everywhere
	_ = signer.Init(sigName, nil)
	_ = verifier.Init(sigName, nil)
	pubKey, _ := signer.GenerateKeyPair()
	wrongPubKey := oqs.RandomBytes(len(pubKey))
	m := sigMessage(sigName, msg)
	signature, _ := signer.Sign(m)
	isValid, _ := verifier.Verify(m, signature, wrongPubKey)
	if isValid {
		// t.Errorf is thread-safe
		t.Errorf("%s: signature verification should have failed", sigName)
	}
}

// TestSignatureCorrectness tests all enabled signatures.
func TestSignatureCorrectness(t *testing.T) {
	// Disable some sigs in macOS/OSX
	if runtime.GOOS == "darwin" {
		disabledSigPatterns = []string{}
	}
	// Disable some sigs in Windows
	if runtime.GOOS == "windows" {
		disabledSigPatterns = []string{}
	}
	msg := []byte("This is our favourite message to sign")
	// First test sigs that belong to noThreadSigPatterns[] in the main
	// goroutine, due to issues with stack size being too small in macOS or
	// Windows
	cnt := 0
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			cnt++
			continue
		}
		// Issues with stack size being too small
		if stringMatchSlice(sigName, noThreadSigPatterns) {
			cnt++
			testSigCorrectness(sigName, msg, false, t)
		}
	}
	// Test the remaining sigs in separate goroutines
	wgSigCorrectness.Add(len(oqs.EnabledSigs()) - cnt)
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			continue
		}
		if !stringMatchSlice(sigName, noThreadSigPatterns) {
			go testSigCorrectness(sigName, msg, true, t)
		}
	}
	wgSigCorrectness.Wait()
}

// TestSignatureCorrectnessWithCtxStr tests all enabled signatures that support context strings.
func TestSignatureCorrectnessWithCtxStr(t *testing.T) {
	// Disable some sigs in macOS/OSX
	if runtime.GOOS == "darwin" {
		disabledSigPatterns = []string{}
	}
	// Disable some sigs in Windows
	if runtime.GOOS == "windows" {
		disabledSigPatterns = []string{}
	}
	msg := []byte("This is our favourite message to sign")
	// First test sigs that belong to noThreadSigPatterns[] in the main
	// goroutine, due to issues with stack size being too small in macOS or
	// Windows
	cnt := 0
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			cnt++
			continue
		}
		// Issues with stack size being too small
		if stringMatchSlice(sigName, noThreadSigPatterns) {
			cnt++
			testSigCorrectnessWithCtxStr(sigName, msg, false, t)
		}
	}
	// Test the remaining sigs in separate goroutines
	wgSigCorrectness.Add(len(oqs.EnabledSigs()) - cnt)
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			continue
		}
		if !stringMatchSlice(sigName, noThreadSigPatterns) {
			go testSigCorrectnessWithCtxStr(sigName, msg, true, t)
		}
	}
	wgSigCorrectness.Wait()
}

// TestSignatureWrongSignature tests the wrong signature regime of all enabled
// signatures.
func TestSignatureWrongSignature(t *testing.T) {
	// Disable some sigs in macOS/OSX
	if runtime.GOOS == "darwin" {
		disabledSigPatterns = []string{}
	}
	// Disable some sigs in Windows
	if runtime.GOOS == "windows" {
		disabledSigPatterns = []string{}
	}
	msg := []byte("This is our favourite message to sign")
	// First test sigs that belong to noThreadSigPatterns[] in the main
	// goroutine, due to issues with stack size being too small in macOS or
	// Windows
	cnt := 0
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			cnt++
			continue
		}
		// Issues with stack size being too small
		if stringMatchSlice(sigName, noThreadSigPatterns) {
			cnt++
			testSigWrongSignature(sigName, msg, false, t)
		}
	}
	// Test the remaining sigs in separate goroutines
	wgSigWrongSignature.Add(len(oqs.EnabledSigs()) - cnt)
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			wgSigWrongSignature.Done()
			continue
		}
		if !stringMatchSlice(sigName, noThreadSigPatterns) {
			go testSigWrongSignature(sigName, msg, true, t)
		}
	}
	wgSigWrongSignature.Wait()
}

// TestSignatureWrongPublicKey tests the wrong public key regime of all
// enabled signatures.
func TestSignatureWrongPublicKey(t *testing.T) {
	// Disable some sigs in macOS/OSX
	if runtime.GOOS == "darwin" {
		disabledSigPatterns = []string{}
	}
	// Disable some sigs in Windows
	if runtime.GOOS == "windows" {
		disabledSigPatterns = []string{}
	}
	msg := []byte("This is our favourite message to sign")
	// First test sigs that belong to noThreadSigPatterns[] in the main
	// goroutine, due to issues with stack size being too small in macOS or
	// Windows
	cnt := 0
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			cnt++
			continue
		}
		// Issues with stack size being too small
		if stringMatchSlice(sigName, noThreadSigPatterns) {
			cnt++
			testSigWrongPublicKey(sigName, msg, false, t)
		}
	}
	// Test the remaining sigs in separate goroutines
	wgSigWrongPublicKey.Add(len(oqs.EnabledSigs()) - cnt)
	for _, sigName := range oqs.EnabledSigs() {
		if stringMatchSlice(sigName, disabledSigPatterns) {
			continue
		}
		if !stringMatchSlice(sigName, noThreadSigPatterns) {
			go testSigWrongPublicKey(sigName, msg, true, t)
		}
	}
	wgSigWrongPublicKey.Wait()
}

// TestSignatureCtxStrUnsupported tests that a non-empty context string emits an
// error for signatures without context string support.
func TestSignatureCtxStrUnsupported(t *testing.T) {
	context := []byte("liboqs-go context string")
	for _, sigName := range oqs.EnabledSigs() {
		var signer oqs.Signature
		if err := signer.Init(sigName, nil); err != nil {
			signer.Clean()
			continue
		}
		if signer.Details().SigWithCtxSupport {
			signer.Clean()
			continue
		}
		if _, err := signer.SignWithCtxStr([]byte("message"), context); err == nil {
			t.Errorf("%s: SignWithCtxStr with non-empty context should have errored", sigName)
		}
		if _, err := signer.VerifyWithCtxStr([]byte("message"), []byte("sig"), context, []byte("pub")); err == nil {
			t.Errorf("%s: VerifyWithCtxStr with non-empty context should have errored", sigName)
		}
		signer.Clean()
	}
}

// TestSignatureEmptyMessage tests signing an empty message and verifying with an
// empty signature. One algorithm suffices: the empty-slice handling under test
// is algorithm-independent, and a full sweep is too slow for Debug CI builds.
func TestSignatureEmptyMessage(t *testing.T) {
	sigName := "ML-DSA-65"
	if !oqs.IsSigEnabled(sigName) {
		t.Skipf("%s is not enabled", sigName)
	}
	var signer, verifier oqs.Signature
	defer signer.Clean()
	defer verifier.Clean()
	// Ignore potential errors everywhere
	_ = signer.Init(sigName, nil)
	_ = verifier.Init(sigName, nil)
	pubKey, _ := signer.GenerateKeyPair()
	signature, _ := signer.Sign(nil)
	isValid, _ := verifier.Verify(nil, signature, pubKey)
	if !isValid {
		t.Errorf("%s: empty message signature verification failed", sigName)
	}
	isValid, err := verifier.Verify(nil, nil, pubKey)
	if isValid || err == nil {
		t.Errorf("%s: empty signature should have been rejected", sigName)
	}
}

// TestUnsupportedSignature tests that an unsupported signature emits an error.
func TestUnsupportedSignature(t *testing.T) {
	signer := oqs.Signature{}
	defer signer.Clean()
	if err := signer.Init("unsupported_sig", nil); err == nil {
		t.Fatal("Unsupported signature should have emitted an error")
	}
}

// TestSigNameOutOfRange tests that SigName rejects out-of-range algorithm IDs.
func TestSigNameOutOfRange(t *testing.T) {
	for _, id := range []int{-1, oqs.MaxNumberSigs()} {
		if name, err := oqs.SigName(id); err == nil {
			t.Errorf("SigName(%d) = %q, should have emitted an error", id, name)
		}
	}
}
