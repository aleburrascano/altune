import AltuneDownload
import SwiftUI

struct DownloadsSheet: View {
    let service: DownloadsService
    var shownRefusals: [String: String] = [:]

    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    private var items: [DownloadEntry] { service.store.state.lifecycle.items }
    private var runningCount: Int { items.filter { !$0.phase.isSettled }.count }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            HStack(alignment: .firstTextBaseline) {
                Text("Downloads")
                    .textStyle(.title)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityAddTraits(.isHeader)
                Spacer()
                Text(runningCount == 0 ? "None in progress" : "\(runningCount) in progress")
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
            Button("Close") { dismiss() }
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .frame(maxWidth: .infinity)
                .accessibilityIdentifier("downloads-close")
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
                    Text(verbatim: entry.title ?? "Track")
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
                if entry.phase == .failed { retryButton }
            }
            if let refusal {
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
        .accessibilityIdentifier("download-row-\(entry.title ?? entry.trackID)")
    }

    private var phaseColor: Color {
        entry.phase == .failed ? palette.danger : palette.accentText
    }

    private var retryButton: some View {
        Button(isRetrying ? "Retrying…" : "Retry") { retry() }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .disabled(isRetrying)
            .accessibilityLabel("Retry downloading \(entry.title ?? "this track")")
            .accessibilityIdentifier("retry-button")
    }

    private func retry() {
        guard !isRetrying else { return }
        isRetrying = true
        refusal = nil
        Task {
            let outcome = await service.retry(trackID: entry.trackID)
            isRetrying = false
            if case .refused(let reason) = outcome { refusal = reason.message }
        }
    }
}
