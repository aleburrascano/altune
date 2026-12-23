public enum SearchWork: String, Equatable, Sendable {
    case recordSearch = "record_search"
    case readHistory = "read_history"
    case refreshResults = "refresh_results"
    case refreshResultsUnreleased = "refresh_results_unreleased"
    case refreshHit = "refresh_hit"
    case refreshRelated = "refresh_related"
    case refreshAlbumTracks = "refresh_album_tracks"
    case refreshAlbumLibrary = "refresh_album_library"
    case refreshArtistContent = "refresh_artist_content"
    case refreshArtistUnreleased = "refresh_artist_unreleased"
    case refreshArtistLibrary = "refresh_artist_library"
    case readFavorites = "read_favorites"
    case readYear = "read_year"
    case readGuests = "read_guests"
    case saveAllTrack = "save_all_track"

    public var isWrite: Bool {
        switch self {
        case .recordSearch, .saveAllTrack:
            return true
        case .readHistory, .refreshResults, .refreshResultsUnreleased, .refreshHit, .refreshRelated,
            .refreshAlbumTracks, .refreshAlbumLibrary, .refreshArtistContent,
            .refreshArtistUnreleased, .refreshArtistLibrary, .readFavorites, .readYear, .readGuests:
            return false
        }
    }
}
