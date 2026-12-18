import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

public struct LiveAcquisition: AcquisitionPort {
    private let retrier: URLSessionAcquisition
    private let client: any APIProtocol

    public init(
        baseURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        session: URLSession = .shared
    ) {
        retrier = URLSessionAcquisition(baseURL: baseURL, tokens: tokens, session: session)
        client = Client.forServer(
            at: baseURL,
            transport: transport,
            middlewares: [
                AccessTokenMiddleware(tokens: tokens),
                RefusalMiddleware(),
                EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
            ]
        )
    }

    public func retry(trackID: String) async -> RetryOutcome {
        await retrier.retry(trackID: trackID)
    }

    public func status(trackID: String) async -> StatusOutcome {
        let input = Operations.GetV1TracksTrackIdStatus.Input(path: .init(trackId: trackID))
        do {
            let wire = try await client.getV1TracksTrackIdStatus(input).ok.body.json
            guard let status = TrackStatus(rawValue: wire.acquisitionStatus.rawValue) else {
                return .unavailable(.unknown)
            }
            return .reported(
                ServerStatus(
                    trackID: trackID, status: status, failureReason: wire.failureReason,
                    stages: wire.serverFacts.map(Self.stages)))
        } catch {
            return .unavailable(Self.refusal(RequestFailure(from: error)))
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

    private static func refusal(_ failure: RequestFailure) -> RetryRefusal {
        switch failure {
        case .offline: RetryRefusal(.offline)
        case .timedOut: RetryRefusal(.noAnswer)
        case .refused(let kind): RetryRefusal(.answered(code: nil, kind: kind))
        case .unreadableReply, .cancelled: .unknown
        }
    }
}
