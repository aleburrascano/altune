package handler

import "github.com/go-chi/chi/v5"

func (h *DiscoveryHandler) SearchRoutes(r chi.Router) {
	h.search.mountHistory(r, "/search/history")
	h.favorites.onlyYouTube().mount(r, "/search/favorites")
	h.events.mount(r, "/search/events")
}
