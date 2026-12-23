import AltuneSearch
import AltuneShared

@MainActor
private enum TestWrites {
    static func run<Answer: Sendable>(
        _ body: @Sendable (Writing) async throws(RequestFailure) -> Answer
    ) async throws(RequestFailure) -> Answer {
        let marks = WriteMarks<Int>(readCounter: SharedReadCounter())
        let answer: Result<Answer, RequestFailure> = await marks.write(0) { writing in
            do throws(RequestFailure) {
                return .success(try await body(writing))
            } catch {
                return .failure(error)
            }
        }
        return try answer.get()
    }
}

extension SearchServer {
    package func record(query: String) async throws(RequestFailure) {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.record(query: query, writing)
        }
    }

    package func clearHistory() async throws(RequestFailure) {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.clearHistory(writing)
        }
    }
}

extension DetailServer {
    package func reportWrongAlbum(_ report: WrongAlbumReport) async throws(RequestFailure) {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.reportWrongAlbum(report, writing)
        }
    }
}

extension FavoritesServer {
    package func add(_ ref: FavoriteRef) async throws(RequestFailure) -> FavoriteAddOutcome {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.add(ref, writing)
        }
    }

    package func remove(_ ref: FavoriteRef) async throws(RequestFailure) {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.remove(ref, writing)
        }
    }
}

extension LibraryServer {
    package func addTrack(_ track: NewTrack) async throws(RequestFailure) -> SavedTrack {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.addTrack(track, writing)
        }
    }

    package func retryDownload(trackID: TrackID) async throws(RequestFailure) -> RetryOutcome {
        try await TestWrites.run { writing throws(RequestFailure) in
            try await self.retryDownload(trackID: trackID, writing)
        }
    }
}
