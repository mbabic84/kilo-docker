package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mbabic84/kilo-docker/pkg/constants"
	"github.com/mbabic84/kilo-docker/pkg/secretskey"
)

// hostSecretsKeyPath is where kilo-docker bind-mounts the host-generated
// secrets key. The file is optional: older containers without the mount fall
// back to the legacy user-ID-derived key. It is a variable so tests can
// redirect it.
var hostSecretsKeyPath = constants.ContainerSecretsKeyPath

// loadHostSecretsKey returns the host-provided key when the mount is present
// and valid. A missing file is not an error; a malformed or unreadable file is.
func loadHostSecretsKey() (string, bool, error) {
	data, err := os.ReadFile(hostSecretsKeyPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}

	key := strings.TrimSpace(string(data))
	if !secretskey.Valid(key) {
		return "", false, fmt.Errorf("invalid host secrets key in %s (want %d hex characters)", hostSecretsKeyPath, secretskey.HexLength)
	}
	return key, true, nil
}

// storeEncryptionKey returns the key for new writes: the host key when
// available, otherwise the legacy user-ID-derived key.
func storeEncryptionKey(userID string) (string, error) {
	key, ok, err := loadHostSecretsKey()
	if err != nil {
		return "", err
	}
	if ok {
		return key, nil
	}
	return userID, nil
}

// encryptStoreData encrypts plaintext with the preferred store key.
func encryptStoreData(plaintext []byte, userID string) ([]byte, error) {
	key, err := storeEncryptionKey(userID)
	if err != nil {
		return nil, err
	}
	return encryptAES(plaintext, key)
}

// decryptStoreData decrypts ciphertext with the host key when available and
// falls back to the legacy user-ID key. The returned bool reports whether the
// data was decrypted with the fallback while a host key is available, meaning
// the caller should re-encrypt it with the host key.
func decryptStoreData(ciphertext []byte, userID string) ([]byte, bool, error) {
	hostKey, hostKeyAvailable, err := loadHostSecretsKey()
	if err != nil {
		return nil, false, err
	}

	if hostKeyAvailable {
		if plaintext, err := decryptAES(ciphertext, hostKey); err == nil {
			return plaintext, false, nil
		}
	}

	plaintext, err := decryptAES(ciphertext, userID)
	if err != nil {
		return nil, false, err
	}
	return plaintext, hostKeyAvailable, nil
}
