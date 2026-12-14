// Package secretskey defines the on-disk format of the host-provided secrets
// encryption key shared by the host and container CLIs.
package secretskey

import "encoding/hex"

// HexLength is the required key length: 32 bytes encoded as hex.
const HexLength = 64

// Valid reports whether key is 32 bytes encoded as 64 hex characters.
func Valid(key string) bool {
	if len(key) != HexLength {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil
}
