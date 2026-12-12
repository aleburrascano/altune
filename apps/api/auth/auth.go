package auth

import (
	"altune/api/auth/internal/adapters/handler"
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/service"
	"altune/api/auth/internal/wiring"
	"context"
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

type Provisioner struct {
	signUps *service.SignUps
}

func NewProvisioner(d Deps) (*Provisioner, error) {
	svc, err := wiring.NewService(d)
	if err != nil {
		return nil, fmt.Errorf("build the auth module: %w", err)
	}
	return &Provisioner{signUps: svc.SignUps}, nil
}

func (p *Provisioner) CreateUser(ctx context.Context, email, password string) (string, error) {
	id, err := p.signUps.Provision(ctx, email, password)
	if err != nil {
		return "", fmt.Errorf("create user: %w", err)
	}
	return string(id), nil
}

func New(d Deps) (http.Handler, error) {
	routes, err := wiring.New(d)
	if err != nil {
		return nil, fmt.Errorf("build the auth module: %w", err)
	}
	return routes, nil
}
