package domain

import "time"

const minPlausibleYear = 1860

type Year int

func NewYear(year int, now time.Time) (Year, error) {
	if year < minPlausibleYear || year > now.UTC().Year()+1 {
		return 0, NewValidationError("year is implausible")
	}
	return Year(year), nil
}

func (y Year) Int() int { return int(y) }
