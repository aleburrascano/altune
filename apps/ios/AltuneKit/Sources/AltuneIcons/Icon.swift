public enum Icon: String, CaseIterable, Sendable {
    case account
    case add
    case addCircle
    case addCircleFilled
    case addToQueue
    case album
    case artist
    case artistFilled
    case cancelCircle
    case cancelCircleFilled
    case check
    case checkCircle
    case checkCircleFilled
    case chevronDown
    case chevronUp
    case circle
    case cloudDownload
    case delete
    case discover
    case dismiss
    case download
    case erase
    case errorCircle
    case favorite
    case favoriteFilled
    case featured
    case hide
    case library
    case lyrics
    case more
    case next
    case notFound
    case offline
    case pause
    case play
    case playlist
    case previous
    case queue
    case recent
    case removeCircle
    case rename
    case repeatAll
    case repeatOne
    case replay
    case retry
    case retryCircle
    case search
    case settings
    case show
    case shuffle
    case signOut
    case sort
    case theme
    case track
    case volumeHigh
    case volumeLow

    public var systemName: String {
        switch self {
        case .account: "person.crop.circle"
        case .add: "plus"
        case .addCircle: "plus.circle"
        case .addCircleFilled: "plus.circle.fill"
        case .addToQueue: "text.badge.plus"
        case .album: "square.stack"
        case .artist: "person"
        case .artistFilled: "person.fill"
        case .cancelCircle: "xmark.circle"
        case .cancelCircleFilled: "xmark.circle.fill"
        case .check: "checkmark"
        case .checkCircle: "checkmark.circle"
        case .checkCircleFilled: "checkmark.circle.fill"
        case .chevronDown: "chevron.down"
        case .chevronUp: "chevron.up"
        case .circle: "circle"
        case .cloudDownload: "icloud.and.arrow.down"
        case .delete: "trash"
        case .discover: "safari"
        case .dismiss: "xmark"
        case .download: "arrow.down.circle"
        case .erase: "eraser"
        case .errorCircle: "exclamationmark.circle"
        case .favorite: "heart"
        case .favoriteFilled: "heart.fill"
        case .featured: "sparkles"
        case .hide: "eye.slash"
        case .library: "books.vertical"
        case .lyrics: "text.quote"
        case .more: "ellipsis"
        case .next: "forward.fill"
        case .notFound: "questionmark.circle"
        case .offline: "wifi.exclamationmark"
        case .pause: "pause.fill"
        case .play: "play.fill"
        case .playlist: "music.note.list"
        case .previous: "backward.fill"
        case .queue: "list.bullet"
        case .recent: "clock.arrow.circlepath"
        case .removeCircle: "minus.circle"
        case .rename: "pencil"
        case .repeatAll: "repeat"
        case .repeatOne: "repeat.1"
        case .replay: "arrow.counterclockwise"
        case .retry: "arrow.clockwise"
        case .retryCircle: "arrow.clockwise.circle"
        case .search: "magnifyingglass"
        case .settings: "gearshape"
        case .show: "eye"
        case .shuffle: "shuffle"
        case .signOut: "rectangle.portrait.and.arrow.right"
        case .sort: "arrow.up.arrow.down"
        case .theme: "circle.lefthalf.filled"
        case .track: "music.note"
        case .volumeHigh: "speaker.wave.3.fill"
        case .volumeLow: "speaker.fill"
        }
    }
}
