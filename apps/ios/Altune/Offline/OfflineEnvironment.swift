import SwiftUI

private struct OfflineKey: EnvironmentKey {
    static var defaultValue: OfflineControls? { nil }
}

extension EnvironmentValues {
    var offline: OfflineControls? {
        get { self[OfflineKey.self] }
        set { self[OfflineKey.self] = newValue }
    }
}
