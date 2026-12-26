package wiring

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/shared/clock"
	"fmt"
)

type searchParts struct {
	history  *handler.HistoryHandler
	favorite *handler.FavoriteHandler
	event    *handler.EventHandler
}

func newSearchParts(d Deps, s handler.DiscoveryServices) (searchParts, error) {
	history, err := handler.NewHistoryHandler(handler.HistoryServices{List: s.History, Record: s.RecordHistory, Clear: s.ClearHistory}, d.RateLimits.History, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the search history handler: %w", err)
	}
	favorite, err := handler.NewFavoriteHandler(s.Favorites, d.RateLimits.Favorites, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the search favourites handler: %w", err)
	}
	event, err := handler.NewEventHandler(s.Event, d.ClientEvents, d.RateLimits.Events, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the search events handler: %w", err)
	}
	return searchParts{history: history, favorite: favorite, event: event}, nil
}
