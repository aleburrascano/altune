import Foundation

public enum IDKind {
    public enum Track {}
    public enum Identity {}
    public enum Favorite {}
    public enum Save {}
    public enum Search {}
    public enum Event {}
    public enum External {}
    public enum Signature {}
    public enum ISRC {}
    public enum MBID {}
    public enum Row {}
}

public struct Identifier<Kind>: Hashable, Sendable {
    public let value: String

    package init(_ value: String) {
        self.value = value
    }
}

public typealias TrackID = Identifier<IDKind.Track>
public typealias IdentityKey = Identifier<IDKind.Identity>
public typealias FavoriteKey = Identifier<IDKind.Favorite>
public typealias SaveKey = Identifier<IDKind.Save>
public typealias SearchID = Identifier<IDKind.Search>
public typealias EventID = Identifier<IDKind.Event>
public typealias ExternalID = Identifier<IDKind.External>
public typealias ResultSignature = Identifier<IDKind.Signature>
public typealias ISRC = Identifier<IDKind.ISRC>
public typealias MBID = Identifier<IDKind.MBID>
public typealias RowID = Identifier<IDKind.Row>

extension Identifier where Kind == IDKind.Event {
    public init(_ uuid: UUID) {
        self.init(uuid.uuidString)
    }
}
