package sms

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"hash"
	"net/url"
	"sort"
	"strings"
)

// SignatureMethod selects the request signing algorithm configured on the
// Vonage account.
type SignatureMethod string

// Supported signature methods.
const (
	// SignatureMD5Hash appends the secret to the parameter string and
	// hashes the result with MD5 (the legacy default).
	SignatureMD5Hash SignatureMethod = "md5hash"
	// SignatureHMACMD5 signs the parameter string with HMAC-MD5.
	SignatureHMACMD5 SignatureMethod = "md5"
	// SignatureHMACSHA1 signs the parameter string with HMAC-SHA1.
	SignatureHMACSHA1 SignatureMethod = "sha1"
	// SignatureHMACSHA256 signs the parameter string with HMAC-SHA256.
	SignatureHMACSHA256 SignatureMethod = "sha256"
	// SignatureHMACSHA512 signs the parameter string with HMAC-SHA512.
	SignatureHMACSHA512 SignatureMethod = "sha512"
)

// signatureBaseString builds the canonical string to sign: parameters sorted
// by name and concatenated as "&name=value", excluding any "sig" parameter.
// "&" and "=" characters inside values are replaced with "_".
func signatureBaseString(params url.Values) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sig" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	cleaner := strings.NewReplacer("&", "_", "=", "_")
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString("&")
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(cleaner.Replace(params.Get(k)))
	}
	return sb.String()
}

// GenerateSignature computes the request signature for params using the given
// secret and method. The "sig" parameter, if present, is ignored.
//
// For SignatureMD5Hash the secret is appended to the sorted "&name=value"
// concatenation and the result is MD5 hashed (lowercase hex). For the HMAC
// methods the same concatenation (without the secret appended) is signed with
// the secret as HMAC key (uppercase hex, matching the Vonage servers).
func GenerateSignature(params url.Values, secret string, method SignatureMethod) string {
	base := signatureBaseString(params)

	if method == SignatureMD5Hash || method == "" {
		sum := md5.Sum([]byte(base + secret))
		return hex.EncodeToString(sum[:])
	}

	var newHash func() hash.Hash
	switch method {
	case SignatureHMACMD5:
		newHash = md5.New
	case SignatureHMACSHA1:
		newHash = sha1.New
	case SignatureHMACSHA256:
		newHash = sha256.New
	case SignatureHMACSHA512:
		newHash = sha512.New
	default:
		return ""
	}

	mac := hmac.New(newHash, []byte(secret))
	mac.Write([]byte(base))
	return strings.ToUpper(hex.EncodeToString(mac.Sum(nil)))
}

// VerifySignature checks the "sig" parameter of an inbound request against a
// signature computed from the remaining parameters. The comparison is
// case-insensitive and constant time.
func VerifySignature(params url.Values, secret string, method SignatureMethod) bool {
	sig := params.Get("sig")
	if sig == "" {
		return false
	}
	expected := GenerateSignature(params, secret, method)
	if expected == "" {
		return false
	}
	return subtle.ConstantTimeCompare(
		[]byte(strings.ToLower(sig)),
		[]byte(strings.ToLower(expected)),
	) == 1
}
