package oqstests

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// destroyChildEnv marks the child process in which TestDestroy calls
// oqs.Destroy, since liboqs-go is unusable in a process after that.
const destroyChildEnv = "LIBOQS_GO_TEST_DESTROY_CHILD"

// destroyChildMarker is printed by the child process once oqs.Destroy returns.
const destroyChildMarker = "liboqs-go: destroy completed"

// cleanupKEMs are tried in order by kemRoundTrip; FrodoKEM-640-AES exercises
// the AES objects liboqs prefetches from OpenSSL (when built with OpenSSL).
var cleanupKEMs = []string{"FrodoKEM-640-AES", "ML-KEM-768"}

// kemRoundTrip runs a key generation, encapsulation and decapsulation with the
// first enabled KEM of cleanupKEMs.
func kemRoundTrip() error {
	for _, kemName := range cleanupKEMs {
		if !oqs.IsKEMEnabled(kemName) {
			continue
		}
		var client, server oqs.KeyEncapsulation
		defer client.Clean()
		defer server.Clean()
		if err := client.Init(kemName, nil); err != nil {
			return err
		}
		if err := server.Init(kemName, nil); err != nil {
			return err
		}
		pk, err := client.GenerateKeyPair()
		if err != nil {
			return err
		}
		ciphertext, ssServer, err := server.EncapSecret(pk)
		if err != nil {
			return err
		}
		ssClient, err := client.DecapSecret(ciphertext)
		if err != nil {
			return err
		}
		if !bytes.Equal(ssClient, ssServer) {
			return errors.New(kemName + ": shared secrets do not coincide")
		}
		return nil
	}
	return errors.New("none of the KEMs used by the cleanup tests is enabled")
}

// TestDestroy tests that oqs.Destroy releases liboqs resources after use
// without crashing, and that calling it twice is safe. It runs in a child
// process because no liboqs-go function may be called after oqs.Destroy.
func TestDestroy(t *testing.T) {
	if os.Getenv(destroyChildEnv) == "1" {
		if err := kemRoundTrip(); err != nil {
			t.Fatal(err)
		}
		oqs.Destroy()
		oqs.Destroy()
		if _, err := os.Stdout.WriteString(destroyChildMarker + "\n"); err != nil {
			t.Fatal(err)
		}
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestDestroy$", "-test.v")
	cmd.Env = append(os.Environ(), destroyChildEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child process failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), destroyChildMarker) {
		t.Fatalf("child process did not reach oqs.Destroy:\n%s", out)
	}
}

// TestThreadStop tests oqs.ThreadStop from a goroutine locked to its OS
// thread, and that liboqs-go keeps working on other threads afterwards.
func TestThreadStop(t *testing.T) {
	done := make(chan error)
	go func() {
		// Never unlocked: the OS thread terminates when this goroutine exits
		runtime.LockOSThread()
		err := kemRoundTrip()
		oqs.ThreadStop()
		done <- err
	}()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := kemRoundTrip(); err != nil {
		t.Fatalf("liboqs-go failed after another thread called ThreadStop: %v", err)
	}
}
