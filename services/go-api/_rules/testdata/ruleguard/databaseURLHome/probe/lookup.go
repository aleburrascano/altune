package probe

import "os"

func Lookup() (string, bool) {
	return os.LookupEnv("DATABASE_URL")
}
