// Package oqs provides a GO wrapper for the C liboqs quantum-resistant library.
package oqs // import "github.com/open-quantum-safe/liboqs-go/oqs"

/*
#cgo pkg-config: liboqs-go
#include <oqs/oqs.h>
typedef void (*rand_algorithm_ptr)(uint8_t*, size_t);
void randAlgorithmPtr_cgo(uint8_t*, size_t);
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

// zeroByte backs bytePtr for empty slices; only ever read with length 0.
var zeroByte C.uint8_t

// bytePtr returns a pointer to the first byte of b for passing to C, or a valid
// dummy pointer when b is empty (avoids &b[0] panics and NULL derefs in C).
func bytePtr(b []byte) *C.uint8_t {
	if len(b) == 0 {
		return &zeroByte
	}
	return (*C.uint8_t)(unsafe.Pointer(&b[0]))
}

/**************** Misc functions ****************/

// LiboqsVersion retrieves the underlying liboqs version string.
func LiboqsVersion() string {
	return C.GoString(C.OQS_version())
}

// MemCleanse sets to zero the content of a byte slice by invoking the liboqs
// OQS_MEM_cleanse() function. Use it to clean "hot" memory areas, such as
// secret keys etc.
func MemCleanse(v []byte) {
	C.OQS_MEM_cleanse(unsafe.Pointer(bytePtr(v)), C.size_t(len(v)))
}

// destroyOnce makes Destroy idempotent.
var destroyOnce sync.Once

// Destroy releases the resources that liboqs holds for the whole process,
// such as the OpenSSL objects it prefetches, by invoking the liboqs
// OQS_destroy() function. Calling it is optional, since the operating system
// reclaims these resources at exit; it is useful e.g. to keep leak checkers
// quiet.
//
// Call Destroy only once the program has finished using liboqs-go, after all
// goroutines that use it have returned. After Destroy, no other liboqs-go
// function may be called: liboqs does not re-create the freed objects, and
// operations that need them terminate the process. Calling Destroy again has no
// effect.
func Destroy() {
	destroyOnce.Do(func() {
		C.OQS_destroy()
	})
}

// ThreadStop releases the OpenSSL resources that liboqs allocated for the
// calling OS thread, by invoking the liboqs OQS_thread_stop() function. It
// has an effect only when liboqs is built with OpenSSL.
//
// Goroutines are not tied to OS threads, so ThreadStop is only meaningful in a
// goroutine that has called runtime.LockOSThread and is about to return
// without unlocking, which makes the Go runtime terminate the thread. Make it
// the last liboqs-go call on that thread. Other threads are unaffected.
func ThreadStop() {
	C.OQS_thread_stop()
}

/**************** END Misc functions ****************/

/**************** KEMs ****************/

// List of enabled KEM algorithms, populated by init().
var enabledKEMs []string

// List of supported KEM algorithms, populated by init().
var supportedKEMs []string

// MaxNumberKEMs returns the maximum number of supported KEM algorithms.
func MaxNumberKEMs() int {
	return int(C.OQS_KEM_alg_count())
}

// IsKEMEnabled returns true if a KEM algorithm is enabled, and false otherwise.
func IsKEMEnabled(algName string) bool {
	result := C.OQS_KEM_alg_is_enabled(C.CString(algName))
	return result != 0
}

// IsKEMSupported returns true if a KEM algorithm is supported, and false
// otherwise.
func IsKEMSupported(algName string) bool {
	for i := range supportedKEMs {
		if supportedKEMs[i] == algName {
			return true
		}
	}
	return false
}

// KEMName returns the KEM algorithm name from its corresponding numerical ID.
func KEMName(algID int) (string, error) {
	if algID >= MaxNumberKEMs() {
		return "", errors.New("algorithm ID out of range")
	}
	return C.GoString(C.OQS_KEM_alg_identifier(C.size_t(algID))), nil
}

// SupportedKEMs returns the list of supported KEM algorithms.
func SupportedKEMs() []string {
	return supportedKEMs
}

// EnabledKEMs returns the list of enabled KEM algorithms.
func EnabledKEMs() []string {
	return enabledKEMs
}

// Initializes liboqs and the lists enabledKEMs and supportedKEMs.
func init() {
	C.OQS_init()
	for i := 0; i < MaxNumberKEMs(); i++ {
		KEMName, _ := KEMName(i)
		supportedKEMs = append(supportedKEMs, KEMName)
		if IsKEMEnabled(KEMName) {
			enabledKEMs = append(enabledKEMs, KEMName)
		}
	}
}

/**************** END KEMs ****************/

/**************** KeyEncapsulation ****************/

// KeyEncapsulationDetails defines the KEM algorithm details.
type KeyEncapsulationDetails struct {
	Name               string
	Version            string
	ClaimedNISTLevel   int
	IsINDCCA           bool
	LengthPublicKey    int
	LengthSecretKey    int
	LengthCiphertext   int
	LengthSharedSecret int
	// LengthKeypairSeed is the seed length, in bytes, for
	// KeyEncapsulation.GenerateKeyPairDerand, or 0 if the KEM does not support
	// derandomized key generation.
	LengthKeypairSeed int
	// LengthEncapsSeed is the seed length, in bytes, for
	// KeyEncapsulation.EncapSecretDerand, or 0 if the KEM does not support
	// derandomized encapsulation.
	LengthEncapsSeed int
}

// String converts the KEM algorithm details to a string representation. Use
// this method to pretty-print the KEM algorithm details, e.g.
// fmt.Println(client.Details()).
func (kemDetails KeyEncapsulationDetails) String() string {
	return fmt.Sprintf("Name: %s\n"+
		"Version: %s\n"+
		"Claimed NIST level: %d\n"+
		"Is IND_CCA: %v\n"+
		"Length public key (bytes): %d\n"+
		"Length secret key (bytes): %d\n"+
		"Length ciphertext (bytes): %d\n"+
		"Length shared secret (bytes): %d\n"+
		"Length keypair seed (bytes): %d\n"+
		"Length encapsulation seed (bytes): %d",
		kemDetails.Name,
		kemDetails.Version,
		kemDetails.ClaimedNISTLevel,
		kemDetails.IsINDCCA,
		kemDetails.LengthPublicKey,
		kemDetails.LengthSecretKey,
		kemDetails.LengthCiphertext,
		kemDetails.LengthSharedSecret,
		kemDetails.LengthKeypairSeed,
		kemDetails.LengthEncapsSeed)
}

// KeyEncapsulation defines the KEM main data structure.
type KeyEncapsulation struct {
	kem        *C.OQS_KEM
	secretKey  []byte
	algDetails KeyEncapsulationDetails
}

// String converts the KEM algorithm name to a string representation. Use this
// method to pretty-print the KEM algorithm name, e.g. fmt.Println(client).
func (kem KeyEncapsulation) String() string {
	return fmt.Sprintf("Key encapsulation mechanism: %s",
		kem.algDetails.Name)
}

// Init initializes the KEM data structure with an algorithm name and a secret
// key. If the secret key is null, then the user must invoke the
// KeyEncapsulation.GenerateKeyPair method to generate the pair of
// secret key/public key.
func (kem *KeyEncapsulation) Init(algName string, secretKey []byte) error {
	if !IsKEMEnabled(algName) {
		// perhaps it's supported
		if IsKEMSupported(algName) {
			return errors.New(`"` + algName + `" KEM is not enabled by OQS`)
		}
		return errors.New(`"` + algName + `" KEM is not supported by OQS`)
	}
	kem.kem = C.OQS_KEM_new(C.CString(algName))
	kem.secretKey = secretKey
	kem.algDetails.Name = C.GoString(kem.kem.method_name)
	kem.algDetails.Version = C.GoString(kem.kem.alg_version)
	kem.algDetails.ClaimedNISTLevel = int(kem.kem.claimed_nist_level)
	kem.algDetails.IsINDCCA = bool(kem.kem.ind_cca)
	kem.algDetails.LengthPublicKey = int(kem.kem.length_public_key)
	kem.algDetails.LengthSecretKey = int(kem.kem.length_secret_key)
	kem.algDetails.LengthCiphertext = int(kem.kem.length_ciphertext)
	kem.algDetails.LengthSharedSecret = int(kem.kem.length_shared_secret)
	kem.algDetails.LengthKeypairSeed = int(kem.kem.length_keypair_seed)
	kem.algDetails.LengthEncapsSeed = int(kem.kem.length_encaps_seed)
	return nil
}

// Details returns the KEM algorithm details.
func (kem *KeyEncapsulation) Details() KeyEncapsulationDetails {
	return kem.algDetails
}

// GenerateKeyPair generates a pair of secret key/public key and returns the
// public key. The secret key is stored inside the kem receiver. The secret key
// is not directly accessible, unless one exports it with
// KeyEncapsulation.ExportSecretKey method.
func (kem *KeyEncapsulation) GenerateKeyPair() ([]byte, error) {
	publicKey := make([]byte, kem.algDetails.LengthPublicKey)
	kem.secretKey = make([]byte, kem.algDetails.LengthSecretKey)

	rv := C.OQS_KEM_keypair(
		kem.kem,
		(*C.uint8_t)(unsafe.Pointer(&publicKey[0])),
		(*C.uint8_t)(unsafe.Pointer(&kem.secretKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return nil, errors.New("can not generate keypair")
	}

	return publicKey, nil
}

// GenerateKeyPairDerand deterministically generates a pair of secret
// key/public key from seed and returns the public key. As with
// KeyEncapsulation.GenerateKeyPair, the secret key is stored inside the kem
// receiver.
//
// The seed must be exactly Details().LengthKeypairSeed bytes long. Only some
// KEMs support derandomized key generation (in liboqs 0.17.0, only ML-KEM, for
// which the seed is the 64-byte d || z seed of FIPS 203); for all others
// LengthKeypairSeed is 0 and an error is returned. The seed fully determines
// the secret key: generate it with a cryptographically secure RNG and protect
// it like the secret key itself.
func (kem *KeyEncapsulation) GenerateKeyPairDerand(seed []byte) ([]byte, error) {
	if kem.algDetails.LengthKeypairSeed == 0 {
		return nil, errors.New(`"` + kem.algDetails.Name +
			`" KEM does not support derandomized keypair generation`)
	}
	if len(seed) != kem.algDetails.LengthKeypairSeed {
		return nil, errors.New("incorrect seed length")
	}

	publicKey := make([]byte, kem.algDetails.LengthPublicKey)
	secretKey := make([]byte, kem.algDetails.LengthSecretKey)

	rv := C.OQS_KEM_keypair_derand(
		kem.kem,
		bytePtr(publicKey),
		bytePtr(secretKey),
		bytePtr(seed),
	)

	if rv != C.OQS_SUCCESS {
		return nil, errors.New("can not generate keypair")
	}

	kem.secretKey = secretKey
	return publicKey, nil
}

// ExportSecretKey exports the corresponding secret key from the kem receiver.
func (kem *KeyEncapsulation) ExportSecretKey() []byte {
	return kem.secretKey
}

// EncapSecret encapsulates a secret using a public key and returns the
// corresponding ciphertext and shared secret.
func (kem *KeyEncapsulation) EncapSecret(publicKey []byte) (ciphertext,
	sharedSecret []byte, err error,
) {
	if len(publicKey) != kem.algDetails.LengthPublicKey {
		return nil, nil, errors.New("incorrect public key length")
	}

	ciphertext = make([]byte, kem.algDetails.LengthCiphertext)
	sharedSecret = make([]byte, kem.algDetails.LengthSharedSecret)

	rv := C.OQS_KEM_encaps(
		kem.kem,
		(*C.uint8_t)(unsafe.Pointer(&ciphertext[0])),
		(*C.uint8_t)(unsafe.Pointer(&sharedSecret[0])),
		(*C.uint8_t)(unsafe.Pointer(&publicKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return nil, nil, errors.New("can not encapsulate secret")
	}

	return ciphertext, sharedSecret, nil
}

// EncapSecretDerand deterministically encapsulates a secret using a public key
// and seed, and returns the corresponding ciphertext and shared secret.
//
// The seed must be exactly Details().LengthEncapsSeed bytes long. Only some
// KEMs support derandomized encapsulation (in liboqs 0.17.0, only ML-KEM); for
// all others LengthEncapsSeed is 0 and an error is returned. The seed fully
// determines the shared secret: generate it with a cryptographically secure
// RNG, keep it secret, and never reuse it. Prefer KeyEncapsulation.EncapSecret
// unless deterministic encapsulation is required, e.g. for known-answer tests.
func (kem *KeyEncapsulation) EncapSecretDerand(publicKey []byte, seed []byte) (ciphertext,
	sharedSecret []byte, err error,
) {
	if kem.algDetails.LengthEncapsSeed == 0 {
		return nil, nil, errors.New(`"` + kem.algDetails.Name +
			`" KEM does not support derandomized encapsulation`)
	}
	if len(publicKey) != kem.algDetails.LengthPublicKey {
		return nil, nil, errors.New("incorrect public key length")
	}
	if len(seed) != kem.algDetails.LengthEncapsSeed {
		return nil, nil, errors.New("incorrect seed length")
	}

	ciphertext = make([]byte, kem.algDetails.LengthCiphertext)
	sharedSecret = make([]byte, kem.algDetails.LengthSharedSecret)

	rv := C.OQS_KEM_encaps_derand(
		kem.kem,
		bytePtr(ciphertext),
		bytePtr(sharedSecret),
		bytePtr(publicKey),
		bytePtr(seed),
	)

	if rv != C.OQS_SUCCESS {
		return nil, nil, errors.New("can not encapsulate secret")
	}

	return ciphertext, sharedSecret, nil
}

// DecapSecret decapsulates a ciphertexts and returns the corresponding shared
// secret.
func (kem *KeyEncapsulation) DecapSecret(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) != kem.algDetails.LengthCiphertext {
		return nil, errors.New("incorrect ciphertext length")
	}

	if len(kem.secretKey) != kem.algDetails.LengthSecretKey {
		return nil, errors.New("incorrect secret key length, make sure you " +
			"specify one in Init() or run GenerateKeyPair()")
	}

	sharedSecret := make([]byte, kem.algDetails.LengthSharedSecret)
	rv := C.OQS_KEM_decaps(
		kem.kem,
		(*C.uint8_t)(unsafe.Pointer(&sharedSecret[0])),
		(*C.uchar)(unsafe.Pointer(&ciphertext[0])),
		(*C.uint8_t)(unsafe.Pointer(&kem.secretKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return nil, errors.New("can not decapsulate secret")
	}

	return sharedSecret, nil
}

// Clean zeroes-in the stored secret key and resets the kem receiver. One can
// reuse the KEM by re-initializing it with the KeyEncapsulation.Init method.
func (kem *KeyEncapsulation) Clean() {
	if len(kem.secretKey) > 0 {
		MemCleanse(kem.secretKey)
	}
	C.OQS_KEM_free(kem.kem)
	*kem = KeyEncapsulation{}
}

/**************** END KeyEncapsulation ****************/

/**************** Sigs ****************/

// List of enabled signature algorithms, populated by init().
var enabledSigs []string

// List of supported signature algorithms, populated by init().
var supportedSigs []string

// MaxNumberSigs returns the maximum number of supported signature algorithms.
func MaxNumberSigs() int {
	return int(C.OQS_SIG_alg_count())
}

// IsSigEnabled returns true if a signature algorithm is enabled, and false
// otherwise.
func IsSigEnabled(algName string) bool {
	result := C.OQS_SIG_alg_is_enabled(C.CString(algName))
	return result != 0
}

// IsSigSupported returns true if a signature algorithm is supported, and false
// otherwise.
func IsSigSupported(algName string) bool {
	for i := range supportedSigs {
		if supportedSigs[i] == algName {
			return true
		}
	}
	return false
}

// SigName returns the signature algorithm name from its corresponding
// numerical ID.
func SigName(algID int) (string, error) {
	if algID >= MaxNumberSigs() {
		return "", errors.New("algorithm ID out of range")
	}
	return C.GoString(C.OQS_SIG_alg_identifier(C.size_t(algID))), nil
}

// SupportedSigs returns the list of supported signature algorithms.
func SupportedSigs() []string {
	return supportedSigs
}

// EnabledSigs returns the list of enabled signature algorithms.
func EnabledSigs() []string {
	return enabledSigs
}

// Initializes the lists enabledSigs and supportedSigs.
func init() {
	for i := 0; i < MaxNumberSigs(); i++ {
		sigName, _ := SigName(i)
		supportedSigs = append(supportedSigs, sigName)
		if IsSigEnabled(sigName) {
			enabledSigs = append(enabledSigs, sigName)
		}
	}
}

/**************** END Sigs ****************/

/**************** Signature ****************/

// SignatureDetails defines the signature algorithm details.
type SignatureDetails struct {
	Name               string
	Version            string
	ClaimedNISTLevel   int
	IsEUFCMA           bool
	IsSUFCMA           bool
	SigWithCtxSupport  bool
	LengthPublicKey    int
	LengthSecretKey    int
	MaxLengthSignature int
}

// String converts the signature algorithm details to a string representation.
// Use this method to pretty-print the signature algorithm details, e.g.
// fmt.Println(signer.Details()).
func (sigDetails SignatureDetails) String() string {
	return fmt.Sprintf("Name: %s\n"+
		"Version: %s\n"+
		"Claimed NIST level: %d\n"+
		"Is EUF_CMA: %v\n"+
		"Is SUF_CMA: %v\n"+
		"Supports context string: %v\n"+
		"Length public key (bytes): %d\n"+
		"Length secret key (bytes): %d\n"+
		"Maximum length signature (bytes): %d",
		sigDetails.Name,
		sigDetails.Version,
		sigDetails.ClaimedNISTLevel,
		sigDetails.IsEUFCMA,
		sigDetails.IsSUFCMA,
		sigDetails.SigWithCtxSupport,
		sigDetails.LengthPublicKey,
		sigDetails.LengthSecretKey,
		sigDetails.MaxLengthSignature)
}

// Signature defines the signature main data structure.
type Signature struct {
	sig        *C.OQS_SIG
	secretKey  []byte
	algDetails SignatureDetails
}

// String converts the signature algorithm name to a string representation.
// Use this method to pretty-print the signature algorithm name, e.g.
// fmt.Println(signer).
func (sig Signature) String() string {
	return fmt.Sprintf("Signature mechanism: %s",
		sig.algDetails.Name)
}

// Init initializes the signature data structure with an algorithm name and a
// secret key. If the secret key is null, then the user must invoke the
// Signature.GenerateKeyPair method to generate the pair of secret key/public
// key.
func (sig *Signature) Init(algName string, secretKey []byte) error {
	if !IsSigEnabled(algName) {
		// perhaps it's supported
		if IsSigSupported(algName) {
			return errors.New(`"` + algName +
				`" signature mechanism is not enabled by OQS`)
		}
		return errors.New(`"` + algName +
			`" signature mechanism is not supported by OQS`)

	}
	sig.sig = C.OQS_SIG_new(C.CString(algName))
	sig.secretKey = secretKey
	sig.algDetails.Name = C.GoString(sig.sig.method_name)
	sig.algDetails.Version = C.GoString(sig.sig.alg_version)
	sig.algDetails.ClaimedNISTLevel = int(sig.sig.claimed_nist_level)
	sig.algDetails.IsEUFCMA = bool(sig.sig.euf_cma)
	sig.algDetails.IsSUFCMA = bool(sig.sig.suf_cma)
	sig.algDetails.SigWithCtxSupport = bool(sig.sig.sig_with_ctx_support)
	sig.algDetails.LengthPublicKey = int(sig.sig.length_public_key)
	sig.algDetails.LengthSecretKey = int(sig.sig.length_secret_key)
	sig.algDetails.MaxLengthSignature = int(sig.sig.length_signature)

	return nil
}

// Details returns the signature algorithm details.
func (sig *Signature) Details() SignatureDetails {
	return sig.algDetails
}

// GenerateKeyPair generates a pair of secret key/public key and returns the
// public key. The secret key is stored inside the sig receiver. The secret key
// is not directly accessible, unless one exports it with
// Signature.ExportSecretKey method.
func (sig *Signature) GenerateKeyPair() ([]byte, error) {
	publicKey := make([]byte, sig.algDetails.LengthPublicKey)
	sig.secretKey = make([]byte, sig.algDetails.LengthSecretKey)

	rv := C.OQS_SIG_keypair(
		sig.sig,
		(*C.uint8_t)(unsafe.Pointer(&publicKey[0])),
		(*C.uint8_t)(unsafe.Pointer(&sig.secretKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return nil, errors.New("can not generate keypair")
	}

	return publicKey, nil
}

// ExportSecretKey exports the corresponding secret key from the sig receiver.
func (sig *Signature) ExportSecretKey() []byte {
	return sig.secretKey
}

// Sign signs a message and returns the corresponding signature.
func (sig *Signature) Sign(message []byte) ([]byte, error) {
	if len(sig.secretKey) != sig.algDetails.LengthSecretKey {
		return nil, errors.New("incorrect secret key length, make sure you " +
			"specify one in Init() or run GenerateKeyPair()")
	}

	signature := make([]byte, sig.algDetails.MaxLengthSignature)
	var lenSig uint64
	rv := C.OQS_SIG_sign(
		sig.sig,
		(*C.uint8_t)(unsafe.Pointer(&signature[0])),
		(*C.size_t)(unsafe.Pointer(&lenSig)),
		bytePtr(message),
		C.size_t(len(message)),
		(*C.uint8_t)(unsafe.Pointer(&sig.secretKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return nil, errors.New("can not sign message")
	}

	return signature[:lenSig], nil
}

// Sign signs a message with context string and returns the corresponding
// signature.
func (sig *Signature) SignWithCtxStr(message []byte, context []byte) ([]byte, error) {
	if len(context) > 0 && !sig.algDetails.SigWithCtxSupport {
		return nil, errors.New("can not sign message with context string")
	}

	if len(sig.secretKey) != sig.algDetails.LengthSecretKey {
		return nil, errors.New("incorrect secret key length, make sure you " +
			"specify one in Init() or run GenerateKeyPair()")
	}

	signature := make([]byte, sig.algDetails.MaxLengthSignature)
	var lenSig uint64
	rv := C.OQS_SIG_sign_with_ctx_str(
		sig.sig,
		(*C.uint8_t)(unsafe.Pointer(&signature[0])),
		(*C.size_t)(unsafe.Pointer(&lenSig)),
		bytePtr(message),
		C.size_t(len(message)),
		bytePtr(context),
		C.size_t(len(context)),
		(*C.uint8_t)(unsafe.Pointer(&sig.secretKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return nil, errors.New("can not sign message")
	}

	return signature[:lenSig], nil
}

// Verify verifies the validity of a signed message, returning true if the
// signature is valid, and false otherwise.
func (sig *Signature) Verify(message []byte, signature []byte,
	publicKey []byte,
) (bool, error) {
	if len(publicKey) != sig.algDetails.LengthPublicKey {
		return false, errors.New("incorrect public key length")
	}

	if len(signature) == 0 || len(signature) > sig.algDetails.MaxLengthSignature {
		return false, errors.New("incorrect signature size")
	}

	rv := C.OQS_SIG_verify(
		sig.sig,
		bytePtr(message),
		C.size_t(len(message)),
		bytePtr(signature),
		C.size_t(len(signature)),
		(*C.uint8_t)(unsafe.Pointer(&publicKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return false, nil
	}

	return true, nil
}

// Verify verifies the validity of a signed message with context string,
// returning true if the signature is valid, and false otherwise.
func (sig *Signature) VerifyWithCtxStr(
	message []byte,
	signature []byte,
	context []byte,
	publicKey []byte,
) (bool, error) {
	if len(context) > 0 && !sig.algDetails.SigWithCtxSupport {
		return false, errors.New("can not sign message with context string")
	}

	if len(publicKey) != sig.algDetails.LengthPublicKey {
		return false, errors.New("incorrect public key length")
	}

	if len(signature) == 0 || len(signature) > sig.algDetails.MaxLengthSignature {
		return false, errors.New("incorrect signature size")
	}

	rv := C.OQS_SIG_verify_with_ctx_str(
		sig.sig,
		bytePtr(message),
		C.size_t(len(message)),
		bytePtr(signature),
		C.size_t(len(signature)),
		bytePtr(context),
		C.size_t(len(context)),
		(*C.uint8_t)(unsafe.Pointer(&publicKey[0])),
	)

	if rv != C.OQS_SUCCESS {
		return false, nil
	}

	return true, nil
}

// Clean zeroes-in the stored secret key and resets the sig receiver. One can
// reuse the signature by re-initializing it with the Signature.Init method.
func (sig *Signature) Clean() {
	if len(sig.secretKey) > 0 {
		MemCleanse(sig.secretKey)
	}
	C.OQS_SIG_free(sig.sig)
	*sig = Signature{}
}

/**************** END Signature ****************/

/**************** Randomness ****************/

/**************** Callbacks ****************/

// randAlgorithmPtrCallback is a global RNG algorithm callback set by
// RandomBytesCustomAlgorithm.
var randAlgorithmPtrCallback func([]byte, int)

// randAlgorithmPtr is automatically invoked by RandomBytesCustomAlgorithm. When
// invoked, the memory is provided by the caller, i.e. RandomBytes or
// RandomBytesInPlace.
//
//export randAlgorithmPtr
func randAlgorithmPtr(randomArray *C.uint8_t, bytesToRead C.size_t) {
	// TODO optimize the copying if possible!
	result := make([]byte, int(bytesToRead))
	randAlgorithmPtrCallback(result, int(bytesToRead))
	p := unsafe.Pointer(randomArray)
	for _, v := range result {
		*(*C.uint8_t)(p) = C.uint8_t(v)
		p = unsafe.Pointer(uintptr(p) + 1)
	}
}

/**************** END Callbacks ****************/

// RandomBytes generates bytesToRead random bytes. This implementation uses
// either the default RNG algorithm ("system"), or whichever algorithm has been
// selected by RandomBytesSwitchAlgorithm.
func RandomBytes(bytesToRead int) []byte {
	result := make([]byte, bytesToRead)
	C.OQS_randombytes(bytePtr(result), C.size_t(bytesToRead))
	return result
}

// RandomBytesInPlace generates bytesToRead random bytes. This implementation
// uses either the default RNG algorithm ("system"), or whichever algorithm has
// been selected by RandomBytesSwitchAlgorithm. If bytesToRead exceeds the size
// of randomArray, only len(randomArray) bytes are read. If bytesToRead is
// negative, no bytes are read.
func RandomBytesInPlace(randomArray []byte, bytesToRead int) {
	if bytesToRead > len(randomArray) {
		bytesToRead = len(randomArray)
	}
	if bytesToRead < 0 {
		bytesToRead = 0
	}
	C.OQS_randombytes(bytePtr(randomArray), C.size_t(bytesToRead))
}

// RandomBytesSwitchAlgorithm switches the core OQS_randombytes to use the
// specified algorithm. Possible values are "system" and "OpenSSL".
// See <oqs/rand.h> liboqs header for more details.
func RandomBytesSwitchAlgorithm(algName string) error {
	if C.OQS_randombytes_switch_algorithm(C.CString(algName)) != C.OQS_SUCCESS {
		return errors.New("can not switch to \"" + algName + "\" algorithm")
	}
	return nil
}

// RandomBytesCustomAlgorithm switches RandomBytes to use the given function.
// This allows additional custom RNGs besides the provided ones. The provided
// RNG function must have the same signature as RandomBytesInPlace,
// i.e. func([]byte, int).
func RandomBytesCustomAlgorithm(fun func([]byte, int)) error {
	if fun == nil {
		return errors.New("the RNG algorithm callback can not be nil")
	}
	randAlgorithmPtrCallback = fun
	C.OQS_randombytes_custom_algorithm(
		(C.rand_algorithm_ptr)(unsafe.Pointer(C.randAlgorithmPtr_cgo)))
	return nil
}

/**************** END Randomness ****************/
