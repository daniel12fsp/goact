package plugin

import (
	"testing"
)

func TestSignatureVerifierBasic(t *testing.T) {
	verifier, err := NewSignatureVerifier()
	if err != nil {
		t.Fatalf("NewSignatureVerifier failed: %v", err)
	}
	if verifier == nil {
		t.Fatal("verifier should not be nil")
	}

	verifier.SetStrict(true)
	if !verifier.strict {
		t.Error("strict should be true")
	}

	verifier.SetStrict(false)
	if verifier.strict {
		t.Error("strict should be false")
	}
}

func TestKeyOperations(t *testing.T) {
	verifier, _ := NewSignatureVerifier()
	pub, _, _ := GenerateKeyPair()

	err := verifier.AddTrustedKey(pub)
	if err != nil {
		t.Fatalf("AddTrustedKey failed: %v", err)
	}

	err = verifier.RemoveTrustedKey(pub)
	if err != nil {
		t.Fatalf("RemoveTrustedKey failed: %v", err)
	}
}

func TestLoadTrustedKeys(t *testing.T) {
	verifier, _ := NewSignatureVerifier()

	keys, err := verifier.LoadTrustedKeys()
	if err != nil {
		t.Fatalf("LoadTrustedKeys failed: %v", err)
	}
	_ = keys
}
