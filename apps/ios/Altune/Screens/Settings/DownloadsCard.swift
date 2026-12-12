import AltuneIcons
import AltuneOffline
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct DownloadsCard: View {
    let offline: OfflineControls

    @Environment(\.palette) private var palette

    var body: some View {
        let stats = offline.stats
        SettingsCard(label: Strings.Settings.Offline.title) {
            SettingsRow(
                icon: Icon.cloudDownload,
                label: stats.usageLabel,
                detail: stats.usageDetail,
                tint: stats.trackCount > 0 ? palette.accentText : palette.textSecondary
            )
            .accessibilityIdentifier("settings-downloads-usage")
        }
        .task(id: offline.service.entries) { offline.refreshBytes() }
        .task { offline.storageShown() }
    }
}

struct RemoveDownloadsRow: View {
    let offline: OfflineControls
    let onRemove: @MainActor () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        let stats = offline.stats
        let failed = offline.lastRemoval == .partial
        ActionButton(.offlineDownloadsRemoveAllOpen, perform: onRemove) {
            SettingsRow(
                icon: Icon.delete,
                label: Strings.Settings.Offline.RemoveAll.action,
                detail: failed ? DownloadStats.partialRemovalMessage : stats.removeDetail,
                status: failed ? Strings.Settings.Offline.RemoveAll.failed : nil,
                tint: palette.danger,
                labelColor: palette.danger,
                detailColor: failed ? palette.danger : nil,
                statusColor: palette.danger,
                isBusy: offline.isRemoving
            )
        }
        .buttonStyle(.plain)
        .disabled(offline.isRemoving)
        .accessibilityIdentifier("settings-remove-downloads")
    }
}
