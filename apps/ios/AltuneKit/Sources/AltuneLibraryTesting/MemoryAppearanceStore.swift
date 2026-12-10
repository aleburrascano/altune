import AltuneLibrary
import Foundation

public final class MemoryAppearanceStore: AppearanceStore, @unchecked Sendable {
    private let lock = NSLock()
    private var value: String?

    public init(_ value: String? = nil) {
        self.value = value
    }

    public func read() -> String? {
        lock.withLock { value }
    }

    public func write(_ value: String) {
        lock.withLock { self.value = value }
    }
}
