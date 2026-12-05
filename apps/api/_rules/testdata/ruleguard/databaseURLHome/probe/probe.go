package probe

import "os"

func Getenv() string {
	return os.Getenv("DATABASE_URL")
}
