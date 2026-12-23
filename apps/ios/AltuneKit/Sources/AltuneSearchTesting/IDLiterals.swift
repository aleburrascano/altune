import AltuneSearch

extension Identifier: ExpressibleByStringLiteral, ExpressibleByStringInterpolation {
    public init(stringLiteral value: String) {
        self.init(value)
    }
}

extension Provider: ExpressibleByStringLiteral {
    public init(stringLiteral value: String) {
        self.init(value)
    }
}

extension ReadMember: ExpressibleByIntegerLiteral {
    package init(integerLiteral value: Int) {
        self.init(value)
    }
}

extension Query: ExpressibleByStringLiteral {
    package init(stringLiteral value: String) {
        guard let query = SearchQuery.query(value) else {
            preconditionFailure("a test query must be searchable: \(value)")
        }
        self = query
    }
}
