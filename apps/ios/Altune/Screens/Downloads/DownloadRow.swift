import AltuneDownload
import AltuneIcons
import AltunePlayerWiring
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct DownloadRow: View {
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
                            service.dismiss(download.trackID)
                        }
                        .accessibilityIdentifier("dismiss-button")
                    }
                }
            }
            if let reason = download.reasonText {
                errorText(reason).accessibilityIdentifier("failure-reason")
            }
            if let refusal = download.refusalText {
                errorText(refusal).accessibilityIdentifier("retry-refusal")
            }
        }
        .padding(.vertical, Tokens.Spacing.md)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("download-row-\(download.names.title ?? download.trackID.value)")
    }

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

    private func errorText(_ text: String) -> some View {
        Text(verbatim: text)
            .textStyle(.caption)
            .foregroundStyle(palette.danger)
            .fixedSize(horizontal: false, vertical: true)
    }

    private var retryButton: some View {
        JourneyActionButton(
            begin: { ClientEvent.beginRetryTapped(env: $0) },
            perform: { journey in
                acquisitions?.retried(download.trackID, journey)
                Task { await service.retry(download.trackID) }
            },
            label: {
                Text(
                    download.retry == .waiting
                        ? Strings.Download.Retry.Pending.status : Strings.Download.Retry.action)
            }
        )
        .buttonStyle(PillButtonStyle(kind: .secondary))
        .disabled(download.retry == .waiting)
        .accessibilityLabel(retryLabel)
        .accessibilityIdentifier("retry-button")
    }
}
