import AltuneIcons
import AltuneOffline
import SwiftUI

struct DownloadsCard: View {
    let offline: OfflineControls

    @Environment(\.palette) private var palette

    var body: some View {
        let stats = offline.stats
        SettingsCard(label: "Offline downloads") {
            SettingsRow(
                icon: Icon.cloudDownload,
                label: stats.usageLabel,
                detail: stats.usageDetail,
                tint: stats.trackCount > 0 ? palette.accentText : palette.textSecondary
            )
            .accessibilityIdentifier("settings-downloads-usage")
        }
        .task(id: offline.service.entries) { offline.refreshBytes() }
    }
}

struct RemoveDownloadsRow: View {
    let offline: OfflineControls
    let onRemove: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        let stats = offline.stats
        let failed = offline.lastRemoval == .partial
        Button(action: onRemove) {
            SettingsRow(
                icon: Icon.delete,
                label: "Remove all downloads",
                detail: failed ? DownloadStats.partialRemovalMessage : stats.removeDetail,
                status: failed ? "Failed" : nil,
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
