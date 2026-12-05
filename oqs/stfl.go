package oqs

/*
#include <stdlib.h>
#include <oqs/oqs.h>
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

/**************** Stateful signatures ****************/

// List of enabled stateful signature algorithms, populated by init().
var enabledStatefulSigs []string

// List of supported stateful signature algorithms, populated by init().
var supportedStatefulSigs []string

// MaxNumberStatefulSigs returns the maximum number of supported stateful
// signature algorithms.
func MaxNumberStatefulSigs() int {
	return int(C.OQS_SIG_STFL_alg_count())
}

// IsStatefulSigEnabled returns true if a stateful signature algorithm is
// enabled, and false otherwise. liboqs disables the stateful signature
// algorithms (XMSS, XMSS^MT and LMS/HSS) by default; build it with
// -DOQS_ENABLE_SIG_STFL_XMSS=ON and/or -DOQS_ENABLE_SIG_STFL_LMS=ON to enable
// them.
func IsStatefulSigEnabled(algName string) bool {
	cAlgName := C.CString(algName)
	defer C.free(unsafe.Pointer(cAlgName))
	return C.OQS_SIG_STFL_alg_is_enabled(cAlgName) != 0
}

// IsStatefulSigSupported returns true if a stateful signature algorithm is
// supported, and false otherwise.
func IsStatefulSigSupported(algName string) bool {
	for i := range supportedStatefulSigs {
		if supportedStatefulSigs[i] == algName {
			return true
		}
	}
	return false
}

// StatefulSigName returns the stateful signature algorithm name from its
// corresponding numerical ID.
func StatefulSigName(algID int) (string, error) {
	if algID < 0 || algID >= MaxNumberStatefulSigs() {
		return "", errors.New("algorithm ID out of range")
	}
	return C.GoString(C.OQS_SIG_STFL_alg_identifier(C.size_t(algID))), nil
}

// SupportedStatefulSigs returns the list of supported stateful signature
// algorithms.
func SupportedStatefulSigs() []string {
	return supportedStatefulSigs
}

// EnabledStatefulSigs returns the list of enabled stateful signature
// algorithms.
func EnabledStatefulSigs() []string {
	return enabledStatefulSigs
}

// Initializes the lists enabledStatefulSigs and supportedStatefulSigs.
func init() {
	for i := 0; i < MaxNumberStatefulSigs(); i++ {
		algName, _ := StatefulSigName(i)
		supportedStatefulSigs = append(supportedStatefulSigs, algName)
		if IsStatefulSigEnabled(algName) {
			enabledStatefulSigs = append(enabledStatefulSigs, algName)
		}
	}
}

/**************** END Stateful signatures ****************/

/**************** StatefulSignature ****************/

// StatefulSignatureDetails defines the stateful signature algorithm details.
type StatefulSignatureDetails struct {
	Name            string
	Version         string
	IsEUFCMA        bool
	IsSUFCMA        bool
	LengthPublicKey int
	LengthSecretKey int
	LengthSignature int
}

// String converts the stateful signature algorithm details to a string
// representation. Use this method to pretty-print the stateful signature
// algorithm details, e.g. fmt.Println(verifier.Details()).
func (details StatefulSignatureDetails) String() string {
	return fmt.Sprintf("Name: %s\n"+
		"Version: %s\n"+
		"Is EUF_CMA: %v\n"+
		"Is SUF_CMA: %v\n"+
		"Length public key (bytes): %d\n"+
		"Length secret key (bytes): %d\n"+
		"Length signature (bytes): %d",
		details.Name,
		details.Version,
		details.IsEUFCMA,
		details.IsSUFCMA,
		details.LengthPublicKey,
		details.LengthSecretKey,
		details.LengthSignature)
}

// StatefulSignature defines the stateful signature (XMSS, XMSS^MT, LMS/HSS)
// main data structure. It supports signature verification only: key
// generation and signing need careful management of the secret key state,
// and liboqs only offers them in builds configured for experimentation.
type StatefulSignature struct {
	sig        *C.OQS_SIG_STFL
	algDetails StatefulSignatureDetails
}

// String converts the stateful signature algorithm name to a string
// representation. Use this method to pretty-print the stateful signature
// algorithm name, e.g. fmt.Println(verifier).
func (sig StatefulSignature) String() string {
	return fmt.Sprintf("Stateful signature mechanism: %s",
		sig.algDetails.Name)
}

// Init initializes the stateful signature data structure with an algorithm
// name.
func (sig *StatefulSignature) Init(algName string) error {
	if !IsStatefulSigEnabled(algName) {
		// perhaps it's supported
		if IsStatefulSigSupported(algName) {
			return errors.New(`"` + algName +
				`" stateful signature mechanism is not enabled by OQS`)
		}
		return errors.New(`"` + algName +
			`" stateful signature mechanism is not supported by OQS`)
	}
	sig.Clean()

	cAlgName := C.CString(algName)
	defer C.free(unsafe.Pointer(cAlgName))
	sig.sig = C.OQS_SIG_STFL_new(cAlgName)
	if sig.sig == nil {
		return errors.New(`can not initialize "` + algName +
			`" stateful signature mechanism`)
	}
	// Only fields common to both layouts of OQS_SIG_STFL: without
	// OQS_ALLOW_STFL_KEY_AND_SIG_GEN, liboqs defines it as OQS_SIG.
	sig.algDetails.Name = C.GoString(sig.sig.method_name)
	sig.algDetails.Version = C.GoString(sig.sig.alg_version)
	sig.algDetails.IsEUFCMA = bool(sig.sig.euf_cma)
	sig.algDetails.IsSUFCMA = bool(sig.sig.suf_cma)
	sig.algDetails.LengthPublicKey = int(sig.sig.length_public_key)
	sig.algDetails.LengthSecretKey = int(sig.sig.length_secret_key)
	sig.algDetails.LengthSignature = int(sig.sig.length_signature)

	return nil
}

// Details returns the stateful signature algorithm details.
func (sig *StatefulSignature) Details() StatefulSignatureDetails {
	return sig.algDetails
}

// Verify verifies the validity of a signed message, returning true if the
// signature is valid, and false otherwise. An error is returned if the
// receiver is not initialized or the public key or signature has the wrong
// length.
func (sig *StatefulSignature) Verify(message []byte, signature []byte,
	publicKey []byte,
) (bool, error) {
	if sig.sig == nil {
		return false, errors.New("stateful signature mechanism is not " +
			"initialized, make sure you run Init()")
	}

	if len(publicKey) != sig.algDetails.LengthPublicKey {
		return false, errors.New("incorrect public key length")
	}

	if len(signature) != sig.algDetails.LengthSignature {
		return false, errors.New("incorrect signature length")
	}

	rv := C.OQS_SIG_STFL_verify(
		sig.sig,
		bytePtr(message),
		C.size_t(len(message)),
		bytePtr(signature),
		C.size_t(len(signature)),
		bytePtr(publicKey),
	)

	if rv != C.OQS_SUCCESS {
		return false, nil
	}

	return true, nil
}

// Clean resets the stateful signature receiver. One can reuse it by
// re-initializing it with the StatefulSignature.Init method.
func (sig *StatefulSignature) Clean() {
	if sig.sig != nil {
		C.OQS_SIG_STFL_free(sig.sig)
	}
	*sig = StatefulSignature{}
}

/**************** END StatefulSignature ****************/
