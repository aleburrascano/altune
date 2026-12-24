import AltuneAPI
import AltuneShared

public struct OpenAPIAcquisition: AcquisitionPort {
    private let client: any APIProtocol
    private let warn: @Sendable (String) -> Void

    public init(client: any APIProtocol, warn: @escaping @Sendable (String) -> Void) {
        self.client = client
        self.warn = warn
    }

    public func retry(trackID: String) async -> RetryOutcome {
        let input = Operations.PostV1TracksTrackIdRetry.Input(path: .init(trackId: trackID))
        do {
            _ = try await client.postV1TracksTrackIdRetry(input)
            return .started
        } catch {
            return .refused(refusal(for: error, during: "the retry of track \(trackID)"))
        }
    }

    public func status(trackID: String) async -> StatusOutcome {
        let input = Operations.GetV1TracksTrackIdStatus.Input(path: .init(trackId: trackID))
        do {
            let wire = try await client.getV1TracksTrackIdStatus(input).ok.body.json
            return .reported(
                ServerStatus(
                    trackID: trackID, status: Self.status(wire.acquisitionStatus),
                    failureReason: wire.failureReason, stages: wire.serverFacts.map(Self.stages)))
        } catch {
            return .unavailable(refusal(for: error, during: "the status check of track \(trackID)"))
        }
    }

    private func refusal(for error: any Error, during call: String) -> RetryRefusal {
        let code = RefusedByServer(from: error)?.code
        let failure = RequestFailure(from: error)
        if failure != .cancelled {
            let details = [Self.name(of: failure), code].compactMap(\.self)
            warn("\(call) failed (\(details.joined(separator: ", ")))")
        }
        switch failure {
        case .offline: return RetryRefusal(.offline)
        case .timedOut: return RetryRefusal(.noAnswer)
        case .refused(let kind): return RetryRefusal(.answered(code: code, kind: kind))
        case .unreadableReply, .cancelled: return .unknown
        }
    }

    private static func name(of failure: RequestFailure) -> String {
        guard case .refused(let kind) = failure else { return "\(failure)" }
        return "\(kind)"
    }

    private static func status(_ wire: Components.Schemas.AcquisitionStatusName) -> TrackStatus {
        switch wire {
        case .pending: .pending
        case .ready: .ready
        case .failed: .failed
        }
    }

    private static func stages(
        _ facts: Components.Schemas.AcquisitionFactsResponse
    ) -> AcquisitionStages {
        AcquisitionStages(
            queueWaitMs: facts.queueWaitMs, searchMs: facts.searchMs, selectMs: facts.selectMs,
            downloadMs: facts.downloadMs, verifyMs: facts.verifyMs, tagMs: facts.tagMs,
            storeMs: facts.storeMs, updateTrackMs: facts.updateTrackMs)
    }
}
