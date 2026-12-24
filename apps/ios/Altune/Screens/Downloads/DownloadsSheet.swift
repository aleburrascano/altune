import AltuneDownload
import AltuneIcons
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct DownloadsSheet: View {
    let service: DownloadsService

    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    private var downloads: DownloadsState { service.store.state }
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
    }
}

private struct DownloadRow: View {
    let download: ShownDownload
    let service: DownloadsService

    @Environment(\.palette) private var palette
    @Environment(\.acquisitions) private var acquisitions

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack(spacing: Tokens.Spacing.md) {
                Artwork(url: nil, size: 44)
                VStack(alignment: .leading, spacing: 3) {
                    Text(verbatim: download.names.title ?? Strings.Download.Entry.Untitled.title)
                        .textStyle(.bodyStrong)
                        .foregroundStyle(palette.textPrimary)
                        .lineLimit(1)
                    if let artist = download.names.artist {
                        Text(verbatim: artist)
                            .textStyle(.caption)
                            .foregroundStyle(palette.textSecondary)
                            .lineLimit(1)
                    }
                    Text(verbatim: download.phase.label)
                        .textStyle(.caption)
                        .foregroundStyle(phaseColor)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if download.phase.isFailed {
                    HStack(spacing: Tokens.Spacing.xs) {
                        if download.retry != .none { retryButton }
                        IconButton(
                            name: .acquisitionTrackDismiss, icon: Icon.dismiss,
                            label: dismissLabel
                        ) {
                            service.dismiss(trackID: download.trackID)
                        }
                        .accessibilityIdentifier("dismiss-button")
                    }
                }
            }
            if let refusal = download.refusalText {
                Text(refusal)
                    .textStyle(.caption)
                    .foregroundStyle(palette.danger)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("retry-refusal")
                    .onAppear { AccessibilityNotification.Announcement(refusal).post() }
            }
        }
        .padding(.vertical, Tokens.Spacing.md)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("download-row-\(download.names.title ?? download.trackID.value)")
    }

    private var isRetrying: Bool { download.retry == .waiting }

    private var retryLabel: String {
        guard let title = download.names.title else { return Strings.Download.Retry.Untitled.label }
        return Strings.Download.Retry.label(title: title)
    }

    private var dismissLabel: String {
        guard let title = download.names.title else {
            return Strings.Download.Dismiss.Untitled.label
        }
        return Strings.Download.Dismiss.label(title: title)
    }

    private var phaseColor: Color {
        download.phase.isFailed ? palette.danger : palette.accentText
    }

    private var retryButton: some View {
        JourneyActionButton(
            begin: { ClientEvent.beginRetryTapped(env: $0) },
            perform: { journey in
                acquisitions?.retried(trackID: download.trackID.value, journey: journey)
                Task { _ = await service.retry(trackID: download.trackID) }
            },
            label: {
                Text(
                    isRetrying
                        ? Strings.Download.Retry.Pending.status : Strings.Download.Retry.action
                )
            }
        )
        .buttonStyle(PillButtonStyle(kind: .secondary))
        .disabled(isRetrying)
        .accessibilityLabel(retryLabel)
        .accessibilityIdentifier("retry-button")
    }
}
