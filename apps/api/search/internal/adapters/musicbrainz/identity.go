package musicbrainz

const birthYearDigits = 4

func parseBirthYear(begin string) int {
	if len(begin) < birthYearDigits {
		return 0
	}
	year := 0
	for _, c := range begin[:birthYearDigits] {
		if c < '0' || c > '9' {
			return 0
		}
		year = year*10 + int(c-'0')
	}
	return year
}
