public enum Screen: String, CaseIterable, Sendable {
    case search
    case track
    case album
    case artist
    case artistUnreleased = "artist_unreleased"
    case library
    case libraryAlbum = "library_album"
    case libraryArtist = "library_artist"
    case libraryPlaylist = "library_playlist"
    case libraryFeaturing = "library_featuring"
    case favorites
    case settings
    case player
    case queue
    case playerOptions = "player_options"
    case signIn = "sign_in"
    case signUp = "sign_up"
    case forgotPassword = "forgot_password"
    case resetPassword = "reset_password"
    case checkEmail = "check_email"
    case linkFailure = "link_failure"
    case linkFailureInSession = "link_failure_in_session"
    case resetLinkExpired = "reset_link_expired"

    public var route: String {
        switch self {
        case .search: return "/search"
        case .track: return "/track/:provider/:externalId"
        case .album: return "/album/:provider/:externalId"
        case .artist: return "/artist/:provider/:externalId"
        case .artistUnreleased: return "/artist/:provider/:externalId/unreleased"
        case .library: return "/library"
        case .libraryAlbum: return "/library/albums/:identityKey"
        case .libraryArtist: return "/library/artists/:identityKey"
        case .libraryPlaylist: return "/library/playlists/:playlistId"
        case .libraryFeaturing: return "/library/featuring"
        case .favorites: return "/favorites"
        case .settings: return "/settings"
        case .player: return "/player"
        case .queue: return "/player/queue"
        case .playerOptions: return "/player/options"
        case .signIn: return "/sign-in"
        case .signUp: return "/sign-up"
        case .forgotPassword: return "/forgot-password"
        case .resetPassword: return "/reset-password"
        case .checkEmail: return "/check-email"
        case .linkFailure: return "/link-failure"
        case .linkFailureInSession: return "/link-failure/session"
        case .resetLinkExpired: return "/reset-password/expired"
        }
    }

    public var isSignedIn: Bool {
        switch self {
        case .search: return true
        case .track: return true
        case .album: return true
        case .artist: return true
        case .artistUnreleased: return true
        case .library: return true
        case .libraryAlbum: return true
        case .libraryArtist: return true
        case .libraryPlaylist: return true
        case .libraryFeaturing: return true
        case .favorites: return true
        case .settings: return true
        case .player: return true
        case .queue: return true
        case .playerOptions: return true
        case .signIn: return false
        case .signUp: return false
        case .forgotPassword: return false
        case .resetPassword: return true
        case .checkEmail: return false
        case .linkFailure: return false
        case .linkFailureInSession: return true
        case .resetLinkExpired: return true
        }
    }
}
