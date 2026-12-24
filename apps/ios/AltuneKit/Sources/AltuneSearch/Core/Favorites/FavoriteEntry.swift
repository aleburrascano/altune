@dynamicMemberLookup
public struct FavoriteEntry: Equatable, Sendable {
    public let key: FavoriteKey
    package let ref: FavoriteRef

    package init(key: FavoriteKey, ref: FavoriteRef) {
        self.key = key
        self.ref = ref
    }

    public subscript<Value>(dynamicMember path: KeyPath<FavoriteRef, Value>) -> Value {
        ref[keyPath: path]
    }
}
