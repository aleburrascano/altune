extension ClientEvent {
    public static func buildResultsShown(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .resultsShown, searchID: searchID, payload: payload)
    }

    public static func buildResultClicked(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .resultClicked, searchID: searchID, payload: payload)
    }

    public static func buildPlay(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .play, searchID: searchID, payload: payload)
    }

    public static func buildSkip(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .skip, searchID: searchID, payload: payload)
    }

    public static func buildCompleted(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .completed, searchID: searchID, payload: payload)
    }

    public static func buildLibraryAdd(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .libraryAdd, searchID: searchID, payload: payload)
    }

    public static func buildSearchFailed(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .searchFailed, searchID: searchID, payload: payload)
    }

    public static func buildSearchDegraded(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .searchDegraded, searchID: searchID, payload: payload)
    }
}
