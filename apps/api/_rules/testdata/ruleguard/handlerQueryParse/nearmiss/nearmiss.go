package nearmiss

import "strconv"

func ParseOutsideHandler(raw string) (int, error) {
	return strconv.Atoi(raw)
}
