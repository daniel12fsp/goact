package plugin

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (
	ErrNoSignature      = errors.New("no signature file found")
	ErrInvalidSignature = errors.New("invalid signature")
	ErrNoPublicKey      = errors.New("no public key found")
	ErrKeyNotTrusted    = errors.New("public key not trusted")
)

type SignatureVerifier struct {
	keysDir string
	strict  bool
}

func NewSignatureVerifier() (*SignatureVerifier, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	keysDir := filepath.Join(homeDir, ".local", "share", "my_bar", "trusted_keys")

	if err := os.MkdirAll(keysDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create keys directory: %w", err)
	}

	return &SignatureVerifier{
		keysDir: keysDir,
		strict:  false,
	}, nil
}

func (v *SignatureVerifier) SetStrict(strict bool) {
	v.strict = strict
}

func (v *SignatureVerifier) KeysDir() string {
	return v.keysDir
}

func (v *SignatureVerifier) VerifyPlugin(pluginPath string) error {
	sigPath := pluginPath + ".sig"

	if _, err := os.Stat(sigPath); os.IsNotExist(err) {
		if v.strict {
			return ErrNoSignature
		}
		return nil
	}

	sigData, err := os.ReadFile(sigPath)
	if err != nil {
		return fmt.Errorf("failed to read signature: %w", err)
	}

	pluginData, err := os.ReadFile(pluginPath)
	if err != nil {
		return fmt.Errorf("failed to read plugin: %w", err)
	}

	keys, err := v.LoadTrustedKeys()
	if err != nil {
		if v.strict {
			return fmt.Errorf("failed to load trusted keys: %w", err)
		}
		return nil
	}

	if len(keys) == 0 {
		if v.strict {
			return ErrNoPublicKey
		}
		return nil
	}

	for _, key := range keys {
		if ed25519.Verify(key, pluginData, sigData) {
			return nil
		}
	}

	return ErrKeyNotTrusted
}

func (v *SignatureVerifier) VerifyPluginWithKey(pluginPath string, publicKey ed25519.PublicKey) error {
	sigPath := pluginPath + ".sig"

	if _, err := os.Stat(sigPath); os.IsNotExist(err) {
		return ErrNoSignature
	}

	sigData, err := os.ReadFile(sigPath)
	if err != nil {
		return fmt.Errorf("failed to read signature: %w", err)
	}

	pluginData, err := os.ReadFile(pluginPath)
	if err != nil {
		return fmt.Errorf("failed to read plugin: %w", err)
	}

	if !ed25519.Verify(publicKey, pluginData, sigData) {
		return ErrInvalidSignature
	}

	return nil
}

func (v *SignatureVerifier) LoadTrustedKeys() ([]ed25519.PublicKey, error) {
	entries, err := os.ReadDir(v.keysDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read keys directory: %w", err)
	}

	var keys []ed25519.PublicKey
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if filepath.Ext(entry.Name()) != ".pub" {
			continue
		}

		keyPath := filepath.Join(v.keysDir, entry.Name())
		keyData, err := os.ReadFile(keyPath)
		if err != nil {
			continue
		}

		if len(keyData) != ed25519.PublicKeySize {
			continue
		}

		keys = append(keys, ed25519.PublicKey(keyData))
	}

	return keys, nil
}

func (v *SignatureVerifier) AddTrustedKey(publicKey ed25519.PublicKey) error {
	keyPath := filepath.Join(v.keysDir, fmt.Sprintf("%x.pub", publicKey[:8]))

	return os.WriteFile(keyPath, publicKey, 0600)
}

func (v *SignatureVerifier) RemoveTrustedKey(publicKey ed25519.PublicKey) error {
	keyPath := filepath.Join(v.keysDir, fmt.Sprintf("%x.pub", publicKey[:8]))

	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		return nil
	}

	return os.Remove(keyPath)
}

func SignPlugin(pluginPath string, privateKey ed25519.PrivateKey) error {
	pluginData, err := os.ReadFile(pluginPath)
	if err != nil {
		return fmt.Errorf("failed to read plugin: %w", err)
	}

	signature := ed25519.Sign(privateKey, pluginData)

	sigPath := pluginPath + ".sig"

	return os.WriteFile(sigPath, signature, 0644)
}

func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(nil)
}
