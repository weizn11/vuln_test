package signing_test

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/signing"
)

func TestMessageUsesUnambiguousFieldBoundaries(t *testing.T) {
	left := signing.Message("workspace-a", "document", "reference")
	right := signing.Message("workspace", "a-document", "reference")
	if bytes.Equal(left, right) {
		t.Fatal("messages with different field boundaries must differ")
	}
}

func TestSignAndVerify(t *testing.T) {
	message := signing.Message("workspace-1", "document-1", "reference-1")
	signature := signing.Sign("shared-secret", message)
	if len(signature) != 64 {
		t.Fatalf("signature length = %d, want 64", len(signature))
	}
	if _, err := hex.DecodeString(signature); err != nil {
		t.Fatalf("signature is not hexadecimal: %v", err)
	}
	if !signing.Verify("shared-secret", message, signature) {
		t.Fatal("valid signature was rejected")
	}

	changed := signing.Message("workspace-1", "document-1", "reference-2")
	if signing.Verify("shared-secret", changed, signature) {
		t.Fatal("signature accepted a changed message")
	}
	if signing.Verify("different-secret", message, signature) {
		t.Fatal("signature accepted a different secret")
	}
	changedSignature := "0" + signature[1:]
	if signature[0] == '0' {
		changedSignature = "1" + signature[1:]
	}
	if signing.Verify("shared-secret", message, changedSignature) {
		t.Fatal("changed signature was accepted")
	}
	if signing.Verify("shared-secret", message, "not-hex") {
		t.Fatal("malformed signature was accepted")
	}
}

func TestVerifyDomainChecksDomainAndMessage(t *testing.T) {
	message := signing.Message("workspace-1", "document-1", "reference-1")
	signature := signing.SignDomain("shared-secret", "shipment.callback/v1", message)
	if !signing.VerifyDomain("shared-secret", "shipment.callback/v1", message, signature) {
		t.Fatal("valid domain signature was rejected")
	}
	if signing.VerifyDomain("shared-secret", "delivery.callback/v1", message, signature) {
		t.Fatal("signature accepted a different domain")
	}
	changed := signing.Message("workspace-1", "document-1", "reference-2")
	if signing.VerifyDomain("shared-secret", "shipment.callback/v1", changed, signature) {
		t.Fatal("domain signature accepted a changed message")
	}
}

func TestDomainMessageUsesUnambiguousBoundaries(t *testing.T) {
	message := []byte("payload")
	signature := signing.SignDomain("shared-secret", "partner", message)
	if signing.VerifyDomain("shared-secret", "part", append([]byte("ner"), message...), signature) {
		t.Fatal("signature accepted shifted domain and message boundaries")
	}
}
