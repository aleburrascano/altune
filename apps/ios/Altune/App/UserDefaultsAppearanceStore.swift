import AltuneLibrary
import Foundation

struct UserDefaultsAppearanceStore: AppearanceStore, @unchecked Sendable {
    private static let key = "appearance"

    let defaults: UserDefaults

    func read() -> String? {
        defaults.string(forKey: Self.key)
    }

    func write(_ value: String) {
        defaults.set(value, forKey: Self.key)
    }
}
