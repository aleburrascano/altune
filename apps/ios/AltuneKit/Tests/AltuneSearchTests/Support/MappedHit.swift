import AltuneSearch
import Foundation

enum MappedHit {
    static func plain(_ kind: HitKind = .track, id: String) -> Hit {
        Hit(kind: kind, title: "One More Time") {
            $0.subtitle = "Daft Punk"
            $0.imageURL = URL(string: "https://img.altune.test/\(id).jpg")
            $0.identityKey = IdentityKey("identity-\(id)")
            $0.favoriteKey = FavoriteKey("fav-\(id)")
            $0.sources = [HitSource(provider: "deezer", externalID: ExternalID(id))]
            $0.resultSignature = "sig"
            $0.confidence = .high
        }
    }

    static func found(
        _ kind: HitKind = .track,
        id: String,
        title: String = "One More Time",
        subtitle: String? = "Daft Punk"
    ) -> Hit {
        Hit(kind: kind, title: title) {
            $0.subtitle = subtitle
            $0.imageURL = URL(string: "https://img.altune.test/\(id).jpg")
            $0.identityKey = IdentityKey("identity-\(id)")
            $0.favoriteKey = FavoriteKey("fav-\(id)")
            $0.sources = [HitSource(provider: "youtube", externalID: ExternalID(id))]
            $0.explicit = false
        }
    }
}
