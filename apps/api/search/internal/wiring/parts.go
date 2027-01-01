package wiring

import (
	"altune/api/search/internal/adapters/handler"
	shellevent "altune/api/search/internal/shell/event"
	shellfavorite "altune/api/search/internal/shell/favorite"
	"altune/api/shared/clock"
	"fmt"
)

type searchParts struct {
	history  *handler.HistoryHandler
	favorite *handler.FavoriteHandler
	event    *handler.EventHandler
}

func newSearchHandlers(d Deps, history handler.HistoryServices, favorites *shellfavorite.Service, recorder *shellevent.Recorder) (searchParts, error) {
	historyHandler, err := handler.NewHistoryHandler(history, d.RateLimits.History, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the search history handler: %w", err)
	}
	favorite, err := handler.NewFavoriteHandler(favorites, d.RateLimits.Favorites, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the search favourites handler: %w", err)
	}
	event, err := handler.NewEventHandler(recorder, d.ClientEvents, d.RateLimits.Events, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the search events handler: %w", err)
	}
	return searchParts{history: historyHandler, favorite: favorite, event: event}, nil
}
