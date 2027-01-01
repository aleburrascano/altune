import AltuneSearch
import AltuneTelemetry

public struct DetailSettlement: Equatable, Sendable {
    public enum Status: Sendable {
        case shown
        case empty
        case failed
    }

    public let kind: EventDetailSettledContentKind
    public let status: Status
    public let count: Int

    public init(kind: EventDetailSettledContentKind, status: Status, count: Int) {
        self.kind = kind
        self.status = status
        self.count = count
    }

    public init?(kind: EventDetailSettledContentKind, list: ListView) {
        switch list {
        case .loading, .pending:
            return nil
        case .error, .failed:
            self.init(kind: kind, status: .failed, count: 0)
        case .empty:
            self.init(kind: kind, status: .empty, count: 0)
        case .items(let hits):
            self.init(kind: kind, status: hits.isEmpty ? .empty : .shown, count: hits.count)
        }
    }
}

private struct OpenedDetail {
    let journey: Journey<ResultTappedStart>
    let searchID: String?
}

private struct DetailLeg {
    let journey: Journey<DetailShownStart>
    let searchID: String?
}

@MainActor
final class DetailJourneys {
    private let recorder: TelemetryRecorder
    private let tapped = JourneyBook<OpenedDetail>()
    private let settledLegs = JourneyBook<DetailLeg>()
    private let leftLegs = JourneyBook<DetailLeg>()
    private let plain = JourneyBook<Bool>()

    init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    func clear() {
        tapped.clear()
        settledLegs.clear()
        leftLegs.clear()
        plain.clear()
    }

    func resultTapped(_ journey: Journey<ResultTappedStart>, subject: String, searchID: String?) {
        tapped.hold(OpenedDetail(journey: journey, searchID: searchID), key: subject)
    }

    func shown(subject: String, kind: EventDetailShownKind) {
        guard !leftLegs.contains(subject), !plain.contains(subject) else { return }
        let opened = tapped.take(subject)
        let searchID = opened?.searchID
        guard Self.leaves(kind) else {
            plain.hold(true, key: subject)
            if let opened {
                recorder.record(
                    ClientEvent.endDetailShown(
                        journey: opened.journey, kind: kind, searchID: searchID))
            } else {
                _ = recorder.begin {
                    ClientEvent.beginDetailShown(env: $0, kind: kind, searchID: searchID)
                }
            }
            return
        }
        let started: Journey<DetailShownStart>
        if let opened {
            recorder.record(
                ClientEvent.endDetailShown(
                    journey: opened.journey, kind: kind, searchID: searchID))
            started = recorder.companion(of: opened.journey) {
                ClientEvent.beginDetailShown(env: $0, kind: kind, searchID: searchID)
            }
        } else {
            started = recorder.begin {
                ClientEvent.beginDetailShown(env: $0, kind: kind, searchID: searchID)
            }
        }
        let left = recorder.companion(of: started) {
            ClientEvent.beginDetailShown(env: $0, kind: kind, searchID: searchID)
        }
        if Self.settles(kind) {
            settledLegs.hold(DetailLeg(journey: started, searchID: searchID), key: subject)
        }
        leftLegs.hold(DetailLeg(journey: left, searchID: searchID), key: subject)
    }

    private static func leaves(_ kind: EventDetailShownKind) -> Bool {
        switch kind {
        case .track, .album, .artist: true
        case .unreleased: false
        }
    }

    private static func settles(_ kind: EventDetailShownKind) -> Bool {
        switch kind {
        case .album, .artist: true
        case .track, .unreleased: false
        }
    }

    func settled(subject: String, _ settlement: DetailSettlement) {
        guard let leg = settledLegs.take(subject) else { return }
        recorder.record(
            ClientEvent.endDetailSettled(
                journey: leg.journey,
                contentStatus: Self.status(settlement.status),
                complete: settlement.status != .failed,
                contentKind: settlement.kind,
                shownCount: settlement.count,
                searchID: leg.searchID))
    }

    func left(subject: String) {
        _ = settledLegs.take(subject)
        _ = plain.take(subject)
        guard let leg = leftLegs.take(subject) else { return }
        recorder.record(ClientEvent.endDetailLeft(journey: leg.journey, searchID: leg.searchID))
    }

    private static func status(
        _ status: DetailSettlement.Status
    ) -> EventDetailSettledContentStatus {
        switch status {
        case .shown: .okValue
        case .empty: .empty
        case .failed: .failed
        }
    }
}
