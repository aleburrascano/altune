import AltuneDownload
import SwiftUI

/// The live acquisition bar above the mini player, with the list it opens and a notice while the
/// event stream is down. It draws nothing when no download is being followed.
struct DownloadsBar: View {
    @Environment(\.downloads) private var downloads
    @State private var isListOpen = false

    var body: some View {
        if let downloads {
            DownloadsBarContent(store: downloads.store, isListOpen: $isListOpen)
                .sheet(isPresented: $isListOpen) {
                    DownloadsSheet(service: downloads)
                        .presentationDetents([.medium, .large])
                        .presentationDragIndicator(.visible)
                }
        }
    }
}

private struct DownloadsBarContent: View {
    let store: DownloadsStore
    @Binding var isListOpen: Bool

    @Environment(\.palette) private var palette

    private var items: [DownloadEntry] { store.state.lifecycle.items }

    var body: some View {
        VStack(spacing: 0) {
            if store.state.stream == .down { streamNotice }
            if !items.isEmpty {
                DownloadsBarButton(display: BarDisplay(items)) { isListOpen = true }
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .animation(.easeOut(duration: 0.24), value: items.isEmpty)
        .onChange(of: items.isEmpty) { _, isEmpty in
            if isEmpty { isListOpen = false }
        }
    }

    private var streamNotice: some View {
        Text("Live download updates are interrupted. Reconnecting…")
            .textStyle(.caption)
            .foregroundStyle(palette.textSecondary)
            .padding(.horizontal, Tokens.Spacing.lg)
            .padding(.vertical, Tokens.Spacing.sm)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(palette.surface)
            .accessibilityIdentifier("downloads-stream-notice")
    }
}

private struct DownloadsBarButton: View {
    let display: BarDisplay
    let onOpen: () -> Void

    @Environment(\.palette) private var palette

    private var spoken: String { "\(display.heading). \(display.label)" }

    var body: some View {
        Button(action: onOpen) {
            HStack(spacing: Tokens.Spacing.md) {
                Artwork(url: nil, size: 40)
                VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                    HStack(spacing: Tokens.Spacing.sm) {
                        Text(verbatim: display.heading)
                            .textStyle(.label)
                            .foregroundStyle(palette.textPrimary)
                            .lineLimit(1)
                            .frame(maxWidth: .infinity, alignment: .leading)
                        Image(systemName: "chevron.up")
                            .font(.system(size: 14, weight: .semibold))
                            .foregroundStyle(palette.textSecondary)
                    }
                    Text(verbatim: display.label)
                        .textStyle(.caption)
                        .foregroundStyle(palette.accentText)
                        .lineLimit(1)
                    DownloadSegments(activeIndex: display.activeIndex)
                        .padding(.top, Tokens.Spacing._2xs)
                }
            }
            .padding(.horizontal, Tokens.Spacing.lg)
            .padding(.vertical, Tokens.Spacing.md)
            .frame(maxWidth: .infinity)
            .background(palette.surface)
            .overlay(alignment: .top) { Rectangle().fill(palette.border).frame(height: 1) }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(spoken). Tap to open the downloads list.")
        .accessibilityIdentifier("downloads-bar")
        .onChange(of: spoken) { _, text in AccessibilityNotification.Announcement(text).post() }
    }
}

private struct DownloadSegments: View {
    let activeIndex: Int

    @Environment(\.palette) private var palette
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var isDim = false

    var body: some View {
        HStack(spacing: Tokens.Spacing.xs) {
            ForEach(BarDisplay.segments.indices, id: \.self) { index in
                Capsule()
                    .fill(index <= activeIndex ? palette.accent : palette.border)
                    .frame(height: 4)
                    .opacity(index == activeIndex && isDim ? 0.45 : 1)
            }
        }
        .accessibilityHidden(true)
        .onAppear {
            guard !reduceMotion else { return }
            withAnimation(.easeInOut(duration: 0.72).repeatForever(autoreverses: true)) {
                isDim = true
            }
        }
    }
}
