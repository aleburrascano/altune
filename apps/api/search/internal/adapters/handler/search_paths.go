package handler

type Parts struct {
	Find       *FindHandler
	Artist     *ArtistHandler
	Album      *AlbumHandler
	Unreleased *UnreleasedHandler
	History    *HistoryHandler
	Favorite   *FavoriteHandler
	Event      *EventHandler
}
