package nearmiss

import "os"

func OtherVariables() (string, bool) {
	_ = os.Getenv("DATABASE_POOL_SIZE")
	return os.LookupEnv("PORT")
}
