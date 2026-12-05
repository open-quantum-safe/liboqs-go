package oqstests

import (
	"strings"
	"testing"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// TestSignatureSUFCMA tests the SUF-CMA flag in the signature details.
func TestSignatureSUFCMA(t *testing.T) {
	// SUF-CMA implies EUF-CMA
	for _, sigName := range oqs.EnabledSigs() {
		var sig oqs.Signature
		if err := sig.Init(sigName, nil); err != nil {
			t.Errorf("%s: %v", sigName, err)
			continue
		}
		details := sig.Details()
		if details.IsSUFCMA && !details.IsEUFCMA {
			t.Errorf("%s: claims SUF-CMA but not EUF-CMA", sigName)
		}
		sig.Clean()
	}

	// Known values: ML-DSA is SUF-CMA, Falcon is not
	for sigName, want := range map[string]bool{
		"ML-DSA-65":  true,
		"Falcon-512": false,
	} {
		if !oqs.IsSigEnabled(sigName) {
			t.Logf("%s is not enabled, skipping", sigName)
			continue
		}
		var sig oqs.Signature
		_ = sig.Init(sigName, nil)
		details := sig.Details()
		if details.IsSUFCMA != want {
			t.Errorf("%s: IsSUFCMA = %v, want %v", sigName, details.IsSUFCMA, want)
		}
		wantStr := "Is SUF_CMA: " + map[bool]string{true: "true", false: "false"}[want]
		if !strings.Contains(details.String(), wantStr) {
			t.Errorf("%s: details string %q does not contain %q", sigName, details.String(), wantStr)
		}
		sig.Clean()
	}
}
