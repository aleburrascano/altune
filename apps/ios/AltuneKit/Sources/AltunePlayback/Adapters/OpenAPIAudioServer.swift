import AltuneAPI
import AltuneShared
import Foundation

struct OpenAPIAudioURLServer: AudioURLServer {
    let api: PlaybackAPI

    func resolve(_ trackIDs: [String]) async throws(RequestFailure) -> AudioURLBatch {
        let input = Operations.PostV1AudioUrls.Input(body: .json(.init(trackIds: trackIDs)))
        let wire = try await api.call { try await api.client.postV1AudioUrls(input).ok.body.json }
        let urls = try wire.urls.map(Self.audioURL)
        return AudioURLBatch(urls: urls, prefetchEnabled: wire.prefetchEnabled)
    }

    /// Only https storage links with a real expiry are accepted: the player hands the url to the
    /// engine as it is.
    private static func audioURL(
        _ wire: Components.Schemas.AudioURLDTO
    ) throws(RequestFailure) -> AudioURL {
        guard let url = URL(string: wire.url), url.scheme?.lowercased() == "https",
            url.host?.isEmpty == false, let expiresAt = ServerTime.parse(wire.expiresAt)
        else { throw RequestFailure.unreadableReply }
        return AudioURL(
            trackID: wire.trackId, url: url, expiresAt: expiresAt, version: wire.version)
    }
}

struct OpenAPIAudioRecoveryServer: AudioRecoveryServer {
    let api: PlaybackAPI

    func recover(trackID: String) async throws(RequestFailure) {
        let input = Operations.PostV1TracksTrackIdAudioRecover.Input(path: .init(trackId: trackID))
        _ = try await api.call {
            try await api.client.postV1TracksTrackIdAudioRecover(input).accepted
        }
    }
}

/// Times the server sends as text: RFC 3339, with or without fractional seconds.
enum ServerTime {
    static func parse(_ text: String) -> Date? {
        let withFraction = ISO8601DateFormatter()
        withFraction.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        if let date = withFraction.date(from: text) { return date }
        let plain = ISO8601DateFormatter()
        plain.formatOptions = [.withInternetDateTime]
        return plain.date(from: text)
    }
}
