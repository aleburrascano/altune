import AltuneAPI
import Foundation

enum WireBody {
    typealias Schema = Components.Schemas

    static func status(
        _ status: Schema.AcquisitionStatusName,
        _ fill: (inout Schema.TrackStatusResponse) -> Void = { _ in }
    ) -> Schema.TrackStatusResponse {
        var body = Schema.TrackStatusResponse(acquisitionStatus: status, id: "t1")
        fill(&body)
        return body
    }

    static func facts(
        _ fill: (inout Schema.AcquisitionFactsResponse) -> Void
    ) -> Schema.AcquisitionFactsResponse {
        var facts = Schema.AcquisitionFactsResponse(
            completedAt: Date(timeIntervalSince1970: 1_767_225_600), elapsedMs: 1_200)
        fill(&facts)
        return facts
    }

    static func running(
        _ tracks: [(id: String, stage: Schema.AcquisitionStage?)],
        hasMore: Bool = false,
        total: Int = 0
    ) -> Schema.RunningDownloadsResponse {
        Schema.RunningDownloadsResponse(
            hasMore: hasMore,
            items: tracks.map {
                Schema.RunningDownloadResponse(
                    artist: "Ada Artist", stage: $0.stage, title: "First Light", trackId: $0.id)
            },
            total: total)
    }

    static func problem(status: Int, code: Schema.Problem.CodePayload) -> Schema.Problem {
        Schema.Problem(code: code, detail: "no", status: status, title: "no", _type: "about:blank")
    }

    static func payload(of event: String, about id: String, attempt: Int? = nil) -> String {
        switch event {
        case "track_acquisition_started":
            encoded(
                Schema.TrackAcquisitionStarted(
                    artist: "Ada Artist", attempt: attempt, title: "First Light", trackId: id))
        case "track_acquisition_progress":
            encoded(
                Schema.TrackAcquisitionProgress(
                    artist: "Ada Artist", stage: .download, title: "First Light", trackId: id))
        case "track_acquisition_completed":
            encoded(Schema.TrackAcquisitionCompleted(attempt: attempt, trackId: id))
        case "track_acquisition_failed":
            encoded(
                Schema.TrackAcquisitionFailed(
                    attempt: attempt, reason: "storage_failed", trackId: id))
        case "track_replace_failed":
            encoded(
                Schema.TrackReplaceFailed(attempt: attempt, reason: "storage_failed", trackId: id))
        case "playlist_created":
            encoded(Schema.PlaylistCreated(name: "Night drive", playlistId: id))
        default:
            encoded(["track_id": id])
        }
    }

    static func encoded(_ value: some Encodable) -> String {
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        encoder.outputFormatting = .sortedKeys
        guard let data = try? encoder.encode(value) else { return "" }
        return String(bytes: data, encoding: .utf8) ?? ""
    }
}
