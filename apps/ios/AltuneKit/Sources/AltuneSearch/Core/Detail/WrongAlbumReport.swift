import Foundation

public struct WrongAlbumReport: Equatable, Sendable {
    package let eventID: EventID
    package let occurredAt: Date
    public let kind: HitKind
    public let provider: String?
    package let externalID: ExternalID?
    public let resultSignature: ResultSignature?

    package init(eventID: EventID, occurredAt: Date, hit: Hit) {
        self.eventID = eventID
        self.occurredAt = occurredAt
        kind = hit.kind
        provider = hit.sources.first?.provider
        externalID = hit.sources.first?.externalID
        resultSignature = hit.resultSignature
    }
}
