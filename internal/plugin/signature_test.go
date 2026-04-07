package plugin

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func TestNewSignatureVerifier(t *testing.T) {
	verifier, err := NewSignatureVerifier()
	if err != nil {
		t.Fatalf("NewSignatureVerifier() failed: %v", err)
	}

	if verifier.keysDir == "" {
		t.Error("keysDir should not be empty")
	}

	homeDir, _ := os.UserHomeDir()
	expectedDir := filepath.Join(homeDir, ".local", "share", "my_bar", "trusted_keys")

	if verifier.keysDir != expectedDir {
		t.Errorf("expected keysDir %s, got %s", expectedDir, verifier.keysDir)
	}
}

func TestSetStrict(t *testing.T) {
	verifier, _ := NewSignatureVerifier()

	verifier.SetStrict(true)
	if !verifier.strict {
		t.Error("strict mode should be enabled")
	}

	verifier.SetStrict(false)
	if verifier.strict {
		t.Error("strict mode should be disabled")
	}
}

func TestVerifyPluginNoSignature(t *testing.T) {
	verifier, _ := NewSignatureVerifier()
	verifier.SetStrict(false)

	tmpFile, err := os.CreateTemp("", "plugin-*.so")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	err = verifier.VerifyPlugin(tmpFile.Name())
	if err != nil {
		t.Errorf("VerifyPlugin should succeed without strict mode: %v", err)
	}
}

func TestVerifyPluginNoSignatureStrict(t *testing.T) {
	verifier, _ := NewSignatureVerifier()
	verifier.SetStrict(true)

	tmpFile, err := os.CreateTemp("", "plugin-*.so")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	err = verifier.VerifyPlugin(tmpFile.Name())
	if err != ErrNoSignature {
		t.Errorf("expected ErrNoSignature, got: %v", err)
	}
}

func TestVerifyPluginWithKey(t *testing.T) {
	verifier, _ := NewSignatureVerifier()

	pubKey, privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	tmpFile, err := os.CreateTemp("", "plugin-*.so")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	defer os.Remove(tmpFile.Name() + ".SIG")
	tmpFile.WriteString("test plugin content")
	tmpFile.Close()

	err = SignPlugin(tmpFile.Name(), privKey)
	if err != nil {
		t.Fatalf("SignPlugin failed: %v", err)
	}

	err = verifier.VerifyPluginWithKey(tmpFile.Name(), pubKey)
	if err != nil {
		t.Errorf("VerifyPluginWithKey should succeed: %v", err)
	}
}

func TestVerifyPluginWithKeyWrongKey(t *testing.T) {
	verifier, _ := NewSignatureVerifier()

	_, privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	wrongPubKey, _, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	tmpFile, err := os.CreateTemp("", "plugin-*.so")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString("test plugin content")
	tmpFile.Close()

	err = SignPlugin(tmpFile.Name(), privKey)
	if err != nil {
		t.Fatalf("SignPlugin failed: %v", err)
	}

	err = verifier.VerifyPluginWithKey(tmpFile.Name(), wrongPubKey)
	if err != ErrInvalidSignature {
		t.Errorf("expected ErrInvalidSignature, got: %v", err)
	}
}

func TestAddRemoveTrustedKey(t *testing.T) {
	verifier, _ := NewSignatureVerifier()

	pubKey, _, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	err = verifier.AddTrustedKey(pubKey)
	if err != nil {
		t.Fatalf("AddTrustedKey failed: %v", err)
	}

	keys, err := verifier.LoadTrustedKeys()
	if err != nil {
		t.Fatalf("LoadTrustedKeys failed: %v", err)
	}

	found := false
	for _, key := range keys {
		if string(key) == string(pubKey) {
			found = true
			break
		}
	}

	if !found {
		t.Error("added key not found in trusted keys")
	}

	err = verifier.RemoveTrustedKey(pubKey)
	if err != nil {
		t.Fatalf("RemoveTrustedKey failed: %v", err)
	}
}

func TestGenerateKeyPair(t *testing.T) {
	pubKey, privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	if len(pubKey) != ed25519.PublicKeySize {
		t.Errorf("public key size should be %d, got %d", ed25519.PublicKeySize, len(pubKey))
	}

	if len(privKey) != ed25519.PrivateKeySize {
		t.Errorf("private key size should be %d, got %d", ed25519.PrivateKeySize, len(privKey))
	}
}

func TestSignPlugin(t *testing.T) {
	_, privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	tmpFile, err := os.CreateTemp("", "plugin-*.so")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	defer os.Remove(tmpFile.Name() + ".sig")
	tmpFile.WriteString("test plugin content")
	tmpFile.Close()

	err = SignPlugin(tmpFile.Name(), privKey)
	if err != nil {
		t.Fatalf("SignPlugin failed: %v", err)
	}

	if _, err := os.Stat(tmpFile.Name() + ".sig"); os.IsNotExist(err) {
		t.Error("signature file should exist")
	}
}
