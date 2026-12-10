import AltuneAPI
import AltuneShared

struct OpenAPILyricsServer: LyricsServer {
    private static let trackKind = "track"

    let api: PlaybackAPI

    func lyrics(for request: LyricsRequest) async throws(RequestFailure) -> Lyrics {
        let input = Operations.GetV1DiscoveryLyrics.Input(
            query: .init(
                kind: Self.trackKind,
                subtitle: request.artist.isEmpty ? nil : request.artist,
                title: request.title))
        let wire = try await api.call {
            try await api.client.getV1DiscoveryLyrics(input).ok.body.json
        }
        return Lyrics(
            plain: wire.plain,
            syncedLines: wire.syncedLines.map {
                SyncedLine(line: $0.line, milliseconds: $0.milliseconds)
            },
            writers: wire.writers,
            copyright: wire.copyright
        )
    }
}
