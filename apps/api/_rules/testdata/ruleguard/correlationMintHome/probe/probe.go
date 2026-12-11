package probe

import "altune/api/shared/correlation"

func Fresh() correlation.ID {
	return correlation.New()
}
