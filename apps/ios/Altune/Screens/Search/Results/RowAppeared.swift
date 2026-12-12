import SwiftUI

private struct RowAppearedKey: EnvironmentKey {
    static let defaultValue: @MainActor @Sendable () -> Void = {}
}

extension EnvironmentValues {
    var rowAppeared: @MainActor @Sendable () -> Void {
        get { self[RowAppearedKey.self] }
        set { self[RowAppearedKey.self] = newValue }
    }
}
