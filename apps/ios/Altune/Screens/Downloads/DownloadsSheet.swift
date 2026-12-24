import AltuneDownload
import AltuneStrings
import SwiftUI

struct DownloadsSheet: View {
    let service: DownloadsService

    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    private var downloads: DownloadsState { service.state }
    private var runningLabel: String {
        downloads.runningCount == 0
            ? Strings.Download.List.Idle.status
            : Strings.Download.List.Running.count(count: downloads.runningCount)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            HStack(alignment: .firstTextBaseline) {
                Text(Strings.Download.List.title)
                    .textStyle(.title)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityAddTraits(.isHeader)
                Spacer()
                Text(runningLabel)
                    .textStyle(.caption)
                    .foregroundStyle(palette.textSecondary)
            }
            if downloads.isInterrupted { InterruptedNotice() }
            ScrollView {
                LazyVStack(spacing: 0) {
                    ForEach(downloads.items) { download in
                        DownloadRow(download: download, service: service)
                    }
                }
            }
            HStack(spacing: Tokens.Spacing.md) {
                if downloads.offersClearFailed {
                    ActionButton(
                        Strings.Download.List.ClearFailed.action,
                        action: .acquisitionListClearFailed
                    ) {
                        service.clearFailed()
                    }
                    .accessibilityIdentifier("downloads-clear-failed")
                }
                ActionButton(Strings.Download.List.Close.action, action: .acquisitionListClose) {
                    dismiss()
                }
                .accessibilityIdentifier("downloads-close")
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .frame(maxWidth: .infinity)
        }
        .padding(.horizontal, Tokens.Spacing.lg)
        .padding(.top, Tokens.Spacing.xl)
        .padding(.bottom, Tokens.Spacing.lg)
        .background(palette.canvas.ignoresSafeArea())
        .onChange(of: downloads.items.isEmpty) { _, isEmpty in
            if isEmpty { dismiss() }
        }
        .onChange(of: downloads) { older, newer in
            for refusal in newer.refusals(since: older) {
                AccessibilityNotification.Announcement(refusal).post()
            }
        }
    }
}
