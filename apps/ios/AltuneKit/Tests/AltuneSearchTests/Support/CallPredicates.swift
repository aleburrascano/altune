import AltuneSearchTesting

extension FakeSearchServer.Call {
    var isSearch: Bool {
        if case .search = self { return true }
        return false
    }

    var isSuggest: Bool {
        if case .suggest = self { return true }
        return false
    }

    var isHistory: Bool { self == .history }

    var isUnreleased: Bool {
        if case .unreleased = self { return true }
        return false
    }
}

extension FakeDetailServer.Call {
    var isAlbumTracks: Bool {
        if case .albumTracks = self { return true }
        return false
    }

    var isRelated: Bool {
        if case .related = self { return true }
        return false
    }

    var isArtistUnreleased: Bool {
        if case .artistUnreleased = self { return true }
        return false
    }

    var isLibrary: Bool {
        if case .library = self { return true }
        return false
    }

    var isWrongAlbum: Bool {
        if case .wrongAlbum = self { return true }
        return false
    }

    var isEnrichment: Bool {
        switch self {
        case .releaseYear, .guestArtists:
            return true
        default:
            return false
        }
    }
}

extension FakeFavoritesServer.Call {
    var isAdd: Bool {
        if case .add = self { return true }
        return false
    }

    var isRemove: Bool {
        if case .remove = self { return true }
        return false
    }
}

extension FakeLibraryServer.Call {
    var isAdd: Bool {
        if case .add = self { return true }
        return false
    }
}
