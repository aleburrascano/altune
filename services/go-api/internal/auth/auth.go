package auth

import (
	"altune/go-api/internal/auth/internal/adapters/handler"
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/service"
	"altune/go-api/internal/auth/internal/wiring"
	"fmt"
	"net/http"
)

type (
	Deps           = wiring.Deps
	Settings       = wiring.Settings
	GoogleSettings = wiring.GoogleSettings
	MailSettings   = wiring.MailSettings
	Limits         = handler.Limits
	Audience       = domain.Audience
	Role           = domain.Role
	ServiceConfig  = service.Settings
)

func New(d Deps) (http.Handler, error) {
	routes, err := wiring.New(d)
	if err != nil {
		return nil, fmt.Errorf("build the auth module: %w", err)
	}
	return routes, nil
}
