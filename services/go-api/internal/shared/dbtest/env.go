package dbtest

import (
	"os"
	"testing"
)

func Getenv(key string) string {
	return os.Getenv(key)
}

func PrependPath(t testing.TB, dir string) {
	t.Helper()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+Getenv("PATH"))
}
