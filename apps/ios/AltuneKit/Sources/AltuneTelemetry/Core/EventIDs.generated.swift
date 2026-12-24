import AltuneShared

public struct EventAppVersionID: EventValue, Hashable, Sendable {
    public static let maxLength = 64

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventCorrelationID: EventValue, Hashable, Sendable {
    public static let maxLength = 64

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventExternalID: EventValue, Hashable, Sendable {
    public static let maxLength = 128

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventOsVersionID: EventValue, Hashable, Sendable {
    public static let maxLength = 32

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventProviderID: EventValue, Hashable, Sendable {
    public static let maxLength = 32

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventProviderStatusID: EventValue, Hashable, Sendable {
    public static let maxLength = 32

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventRouteID: EventValue, Hashable, Sendable {
    public static let maxLength = 128

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventSurfaceID: EventValue, Hashable, Sendable {
    public static let maxLength = 32

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}

public struct EventTrackID: EventValue, Hashable, Sendable {
    public static let maxLength = 64

    public let value: String

    public init?(_ value: String) {
        guard EventID.isValid(value, maxLength: Self.maxLength) else { return nil }
        self.value = value
    }

    var json: JSONValue { .string(value) }
}
