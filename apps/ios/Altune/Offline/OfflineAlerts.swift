import AltuneStrings
import AltuneTelemetry
import SwiftUI

private struct OfflineAlerts: ViewModifier {
    @Environment(\.offline) private var offline

    func body(content: Content) -> some View {
        content.alert(
            offline?.alert?.title ?? "",
            isPresented: Binding(
                get: { offline?.alert != nil },
                set: { if !$0 { offline?.alert = nil } }
            ),
            presenting: offline?.alert
        ) { _ in
            ActionButton(
                Strings.Offline.Alert.Dismiss.action, action: .offlineDownloadsAlertDismiss,
                role: .cancel
            ) {}
        } message: { alert in
            Text(alert.message)
        }
    }
}

extension View {
    func offlineAlerts() -> some View {
        modifier(OfflineAlerts())
    }
}
