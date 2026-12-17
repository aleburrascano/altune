package domain

import "errors"

var ErrNonPublicAddr = errors.New("provider request refused: address is not public")
