package probe

import "strconv"

func Parse(raw string) (int, error) {
	return strconv.Atoi(raw)
}
