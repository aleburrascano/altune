import AltuneAPI
import AltuneShared

package struct OpenAPIAcquisition: AcquisitionPort {
    private let client: any APIProtocol
    private let warn: @Sendable (String) -> Void

    package init(client: any APIProtocol, warn: @escaping @Sendable (String) -> Void) {
        self.client = client
        self.warn = warn
    }

    package func retry(trackID: TrackID) async -> RetryOutcome {
        let input = Operations.PostV1TracksTrackIdRetry.Input(path: .init(trackId: trackID.value))
        do {
            _ = try await client.postV1TracksTrackIdRetry(input)
            return .started
        } catch {
            log(error, during: "the retry of track \(trackID.value)")
            return .refused(Self.refusal(for: error))
        }
    }

    package func status(trackID: TrackID) async -> StatusReport {
        let input = Operations.GetV1TracksTrackIdStatus.Input(path: .init(trackId: trackID.value))
        do {
            let wire = try await client.getV1TracksTrackIdStatus(input).ok.body.json
            let stages = wire.serverFacts.map(Self.stages) ?? AcquisitionStages()
            let attempt = Attempt(wire.attempt)
            switch wire.acquisitionStatus {
            case .pending: return .pending
            case .ready where wire.isRunning == true: return .replacing
            case .ready: return .ended(.ready(stages), attempt: attempt)
            case .failed:
                let reason = ErrorReason(sent: wire.failureReason)
                return .ended(.failed(reason, stages), attempt: attempt)
            }
        } catch {
            if RequestFailure(from: error).isGone { return .missing }
            log(error, during: "the status check of track \(trackID.value)")
            return .unknown
        }
    }

    package func running() async -> RunningTracks? {
        do {
            let wire = try await client.getV1Downloads(.init()).ok.body.json
            return RunningTracks(
                tracks: wire.items.map(Self.listed), partOf: wire.hasMore ? wire.total : nil)
        } catch {
            log(error, during: "the list of running downloads")
            return nil
        }
    }

    private func log(_ error: any Error, during call: String) {
        let failure = RequestFailure(from: error)
        guard failure != .cancelled else { return }
        let details = [Self.name(of: failure), RefusedByServer(from: error)?.code]
        warn("\(call) failed (\(details.compactMap(\.self).joined(separator: ", ")))")
    }

    private static func refusal(for error: any Error) -> RetryRefusal {
        switch RequestFailure(from: error) {
        case .offline: RetryRefusal(.offline)
        case .timedOut: RetryRefusal(.noAnswer)
        case .refused(let kind):
            RetryRefusal(.answered(code: RefusedByServer(from: error)?.code, kind: kind))
        case .unreadableReply, .cancelled: .unknown
        }
    }

    private static func name(of failure: RequestFailure) -> String {
        guard case .refused(let kind) = failure else { return "\(failure)" }
        return "\(kind)"
    }

    private static func listed(
        _ track: Components.Schemas.RunningDownloadResponse
    ) -> ListedTrack {
        ListedTrack(
            id: TrackID(track.trackId),
            phase: InFlightPhase(stage: track.stage?.rawValue) ?? .finding,
            names: TrackNames(title: track.title, artist: track.artist))
    }

    private static func stages(
        _ facts: Components.Schemas.AcquisitionFactsResponse
    ) -> AcquisitionStages {
        AcquisitionStages(
            queueWaitMilliseconds: facts.queueWaitMs,
            searchMilliseconds: facts.searchMs,
            selectMilliseconds: facts.selectMs,
            downloadMilliseconds: facts.downloadMs,
            verifyMilliseconds: facts.verifyMs,
            tagMilliseconds: facts.tagMs,
            storeMilliseconds: facts.storeMs,
            updateTrackMilliseconds: facts.updateTrackMs)
    }
}
