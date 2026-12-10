public protocol AppearanceStore: Sendable {
    func read() -> String?
    func write(_ value: String)
}
