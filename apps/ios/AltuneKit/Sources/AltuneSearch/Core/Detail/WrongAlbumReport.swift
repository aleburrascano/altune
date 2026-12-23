import Foundation

package struct WrongAlbumReport: Equatable, Sendable {
    package let eventID: EventID
    package let occurredAt: Date
    package let kind: HitKind
    package let provider: String?
    package let externalID: ExternalID?
    package let resultSignature: ResultSignature?

    package init(eventID: EventID, occurredAt: Date, hit: Hit) {
        self.eventID = eventID
        self.occurredAt = occurredAt
        kind = hit.kind
        provider = hit.sources.first?.provider.name
        externalID = hit.sources.first?.externalID
        resultSignature = hit.resultSignature
    }
}

extension Hit {
    public var offersWrongAlbumReport: Bool {
        album != nil
    }
}
