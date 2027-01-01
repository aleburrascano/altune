package dbtest

import (
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func LockKey(t testing.TB) int64 {
	t.Helper()
	sum := sha256.Sum256([]byte(packageSchemaID() + "\x00" + t.Name()))
	return int64(binary.BigEndian.Uint64(sum[:8]) >> 1)
}
