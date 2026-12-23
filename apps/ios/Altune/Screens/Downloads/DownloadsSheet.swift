import AltuneDownload
import AltuneIcons
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct DownloadsSheet: View {
    let service: DownloadsService
    var shownRefusals: [String: String] = [:]

    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    private var items: [DownloadEntry] { service.store.state.lifecycle.items }
    private var runningCount: Int { items.filter { !$0.phase.isSettled }.count }
    private var runningLabel: String {
        runningCount == 0
            ? Strings.Download.List.Idle.status
            : Strings.Download.List.Running.count(count: runningCount)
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
                    ForEach(items, id: \.trackID) { entry in
                        DownloadRow(
                            entry: entry, service: service,
                            refusal: shownRefusals[entry.trackID])
                    }
                }
            }
            HStack(spacing: Tokens.Spacing.md) {
                if service.store.state.lifecycle.canClearFailed {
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
        .onChange(of: items.isEmpty) { _, isEmpty in
            if isEmpty { dismiss() }
        }
    }
}

private struct DownloadRow: View {
    let entry: DownloadEntry
    let service: DownloadsService

    @Environment(\.palette) private var palette
    @Environment(\.acquisitions) private var acquisitions
    @State private var isRetrying = false
    @State private var refusal: String?

    init(entry: DownloadEntry, service: DownloadsService, refusal: String?) {
        self.entry = entry
        self.service = service
        _refusal = State(initialValue: refusal)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack(spacing: Tokens.Spacing.md) {
                Artwork(url: nil, size: 44)
                VStack(alignment: .leading, spacing: 3) {
                    Text(verbatim: entry.title ?? Strings.Download.Entry.Untitled.title)
                        .textStyle(.bodyStrong)
                        .foregroundStyle(palette.textPrimary)
                        .lineLimit(1)
                    if let artist = entry.artist {
                        Text(verbatim: artist)
                            .textStyle(.caption)
                            .foregroundStyle(palette.textSecondary)
                            .lineLimit(1)
                    }
                    Text(verbatim: entry.phase.label)
                        .textStyle(.caption)
                        .foregroundStyle(phaseColor)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if entry.phase.isFailed {
                    HStack(spacing: Tokens.Spacing.xs) {
                        retryButton
                        IconButton(
                            name: .acquisitionTrackDismiss, icon: Icon.dismiss,
                            label: dismissLabel
                        ) {
                            service.dismiss(trackID: entry.trackID)
                        }
                        .accessibilityIdentifier("dismiss-button")
                    }
                }
            }
            if let refusal, entry.phase.isFailed {
                Text(refusal)
                    .textStyle(.caption)
                    .foregroundStyle(palette.danger)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("retry-refusal")
                    .onAppear { AccessibilityNotification.Announcement(refusal).post() }
            }
        }
        .padding(.vertical, Tokens.Spacing.md)
        .onChange(of: entry.phase.isFailed) { _, isFailed in
            if !isFailed { refusal = nil }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("download-row-\(entry.title ?? entry.trackID)")
    }

    private var retryLabel: String {
        guard let title = entry.title else { return Strings.Download.Retry.Untitled.label }
        return Strings.Download.Retry.label(title: title)
    }

    private var dismissLabel: String {
        guard let title = entry.title else { return Strings.Download.Dismiss.Untitled.label }
        return Strings.Download.Dismiss.label(title: title)
    }

    private var phaseColor: Color {
        entry.phase.isFailed ? palette.danger : palette.accentText
    }

    private var retryButton: some View {
        JourneyActionButton(
            begin: { ClientEvent.beginRetryTapped(env: $0) },
            perform: { journey in
                acquisitions?.retried(trackID: entry.trackID, journey: journey)
                retry()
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

    private func retry() {
        guard !isRetrying else { return }
        isRetrying = true
        refusal = nil
        Task {
            let outcome = await service.retry(trackID: entry.trackID)
            isRetrying = false
            let phase = service.store.state.lifecycle.entries[entry.trackID]?.phase
            if case .refused(let reason) = outcome, phase?.isFailed == true {
                refusal = reason.message
            }
        }
    }
}
