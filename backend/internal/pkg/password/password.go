// Package password hashes and verifies link passwords with Argon2id, encoded
// in the PHC string format ($argon2id$v=19$m=...,t=...,p=...$salt$hash) so
// the parameters travel with each hash and can be raised later without
// invalidating existing ones.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameters follow the OWASP Password Storage Cheat Sheet minimum for
// Argon2id (19 MiB memory, 2 iterations, 1 degree of parallelism).
const (
	memoryKiB   = 19 * 1024
	iterations  = 2
	parallelism = 1
	saltLen     = 16
	keyLen      = 32
)

var ErrInvalidHash = errors.New("password: invalid encoded hash")

// sem bounds how many Argon2 computations run at once. Each one allocates
// memoryKiB of RAM and burns CPU, so without a cap a burst of unlock attempts
// could exhaust memory or starve the redirect path.
var sem = make(chan struct{}, max(1, runtime.NumCPU()))

func acquire() func() {
	sem <- struct{}{}
	return func() { <-sem }
}

// Hash returns the PHC-encoded Argon2id hash of plain.
func Hash(plain string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	release := acquire()
	key := argon2.IDKey([]byte(plain), salt, iterations, memoryKiB, parallelism, keyLen)
	release()

	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, iterations, parallelism,
		b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify reports whether plain matches the PHC-encoded hash. The comparison of
// derived keys is constant-time.
func Verify(plain, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHash
	}

	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || m == 0 || t == 0 || p == 0 {
		return false, ErrInvalidHash
	}

	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, ErrInvalidHash
	}

	release := acquire()
	got := argon2.IDKey([]byte(plain), salt, t, m, p, uint32(len(want)))
	release()

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
