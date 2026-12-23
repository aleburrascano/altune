import AltuneSearch
import Foundation

enum MappedHit {
    static func plain(_ kind: HitKind = .track, id: String) -> Hit {
        Hit(
            kind: kind, title: "One More Time", subtitle: "Daft Punk",
            imageURL: URL(string: "https://img.altune.test/\(id).jpg"),
            identityKey: IdentityKey("identity-\(id)"), favoriteKey: FavoriteKey("fav-\(id)"),
            sources: [HitSource(provider: "deezer", externalID: ExternalID(id))],
            resultSignature: "sig", confidence: .high)
    }
}
