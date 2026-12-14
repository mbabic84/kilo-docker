package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mbabic84/kilo-docker/pkg/constants"
	"github.com/mbabic84/kilo-docker/pkg/secretskey"
	"github.com/mbabic84/kilo-docker/pkg/utils"
)

// containerSecretsKeyPath is where the host key is mounted inside the
// container. The entrypoint reads it to encrypt/decrypt the stores.
const containerSecretsKeyPath = constants.ContainerSecretsKeyPath

// hostSecretsKeyFile is the host path mounted into the container. It is empty
// only when key generation fails; the start is aborted in that case.
var hostSecretsKeyFile string

// defaultHostSecretsKeyPath returns ~/.config/kilo-docker/secrets.key.
func defaultHostSecretsKeyPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "kilo-docker", "secrets.key"), nil
}

// ensureHostSecretsKey creates the host key on first use and returns its path.
// An existing malformed key is an error so a typo never silently replaces a
// key that may still be needed to decrypt the volume.
func ensureHostSecretsKey() (string, error) {
	path, err := defaultHostSecretsKeyPath()
	if err != nil {
		return "", err
	}
	return ensureHostSecretsKeyAt(path)
}

// ensureHostSecretsKeyAt is the testable form of ensureHostSecretsKey.
func ensureHostSecretsKeyAt(path string) (string, error) {
	if data, err := os.ReadFile(path); err == nil {
		key := strings.TrimSpace(string(data))
		if !secretskey.Valid(key) {
			return "", fmt.Errorf("existing secrets key %s is invalid (want %d hex characters)", path, secretskey.HexLength)
		}
		return path, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	key := hex.EncodeToString(raw) + "\n"
	if err := utils.WriteFileAtomic(path, []byte(key), 0o600); err != nil {
		return "", err
	}
	return path, nil
}
