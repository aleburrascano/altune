package providers

import "altune/go-api/internal/search/internal/domain"

func FetchPaged[T any](
	maxPages int,
	fetch func(page int) ([]T, bool, error),
	onPartial func(page int, err error),
) ([]T, error) {
	var all []T
	for page := 0; page < maxPages; page++ {
		items, more, err := fetch(page)
		if err != nil && page > 0 {
			onPartial(page, err)
			return all, &domain.PartialResultError{Page: page, Err: err}
		}
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if !more {
			break
		}
	}
	return all, nil
}
