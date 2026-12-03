package domain

const (
	MaxIdempotencyKeyLength    = 200
	MaxFeaturedArtistsPerTrack = 100
)

func ValidateIdempotencyKey(key string) error {
	if key == "" {
		return NewValidationError("idempotency_key must not be empty")
	}
	if err := ValidateText(key, "idempotency_key"); err != nil {
		return err
	}
	if len(key) > MaxIdempotencyKeyLength {
		return NewValidationError("idempotency_key exceeds maximum length")
	}
	return nil
}
