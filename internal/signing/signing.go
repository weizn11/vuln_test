// Package signing provides canonical callback messages and HMAC signatures.
package signing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// Message encodes callback fields with an eight-byte length prefix per field.
func Message(workspaceID, documentID, reference string) []byte {
	message := appendField(nil, []byte(workspaceID))
	message = appendField(message, []byte(documentID))
	return appendField(message, []byte(reference))
}

// Sign returns the lowercase hexadecimal HMAC-SHA256 of message.
func Sign(secret string, message []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(message)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify reports whether signature is the expected HMAC-SHA256 for message.
func Verify(secret string, message []byte, signature string) bool {
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(message)
	return hmac.Equal(provided, mac.Sum(nil))
}

// SignDomain signs an unambiguous encoding of domain and message.
func SignDomain(secret, domain string, message []byte) string {
	return Sign(secret, domainMessage(domain, message))
}

// VerifyDomain verifies a signature over an unambiguous encoding of domain and message.
func VerifyDomain(secret, domain string, message []byte, signature string) bool {
	return Verify(secret, domainMessage(domain, message), signature)
}

func domainMessage(domain string, message []byte) []byte {
	encoded := appendField(nil, []byte(domain))
	return appendField(encoded, message)
}

func appendField(dst, field []byte) []byte {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(field)))
	dst = append(dst, length[:]...)
	return append(dst, field...)
}
