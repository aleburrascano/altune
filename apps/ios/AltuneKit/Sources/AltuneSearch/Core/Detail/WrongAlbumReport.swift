import Foundation

public struct WrongAlbumReport: Equatable, Sendable {
    package let eventID: EventID
    package let occurredAt: Date
    public let kind: HitKind
    public let provider: String?
    package let externalID: ExternalID?
    package let resultSignature: ResultSignature?

    package static func isOffered(for hit: Hit) -> Bool {
        hit.album != nil
    }

    package init(eventID: EventID, occurredAt: Date, hit: Hit) {
        self.eventID = eventID
        self.occurredAt = occurredAt
        kind = hit.kind
        provider = hit.sources.first?.provider.name
        externalID = hit.sources.first?.externalID
        resultSignature = hit.resultSignature
    }
}
