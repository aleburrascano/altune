extension Strings {
    public enum Favorites {}
}

extension Strings.Favorites {
    public enum Count {}
    public enum Empty {}
    public enum Group {}
    public enum Load {}
    public enum Loading {}
    public enum Remove {}
    public enum Screen {}
}

extension Strings.Favorites.Count {
    public static func label(count: Int) -> String {
        count == 1 ? "\(count) favourite" : "\(count) favourites"
    }
}

extension Strings.Favorites.Empty {
    public static let body = "Tap the heart on an artist, album or song to keep it here."
    public static let title = "No favourites yet"
}

extension Strings.Favorites.Group {
    public enum Albums {}
    public enum Artists {}
    public enum Playlists {}
    public enum Tracks {}
}

extension Strings.Favorites.Group.Albums {
    public static let title = "Albums"
}

extension Strings.Favorites.Group.Artists {
    public static let title = "Artists"
}

extension Strings.Favorites.Group.Playlists {
    public static let title = "Playlists"
}

extension Strings.Favorites.Group.Tracks {
    public static let title = "Songs"
}

extension Strings.Favorites.Load {
    public static func failed(reason: String) -> String {
        "Couldn't load your favourites. \(reason) Try again."
    }
}

extension Strings.Favorites.Loading {
    public static let status = "Loading favourites…"
}

extension Strings.Favorites.Remove {
    public static func failed(reason: String) -> String {
        "Couldn't remove the favourite. \(reason) Try again."
    }
    public static func label(title: String) -> String {
        "Remove \(title) from favourites"
    }
}

extension Strings.Favorites.Screen {
    public static let title = "Favourites"
}
