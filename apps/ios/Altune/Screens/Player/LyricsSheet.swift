import AltunePlayback
import AltuneStrings
import SwiftUI

struct LyricsSheet: View {
    @Environment(PlayerController.self) private var player
    @Environment(LyricsModel.self) private var lyrics
    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            content
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(palette.canvas)
                .navigationTitle(player.snapshot.current?.title ?? Strings.Playback.Lyrics.title)
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .confirmationAction) {
                        ActionButton(
                            Strings.Playback.Sheet.Done.action, action: .playerUiLyricsBack
                        ) {
                            dismiss()
                        }
                        .accessibilityIdentifier("lyrics-close")
                    }
                }
        }
        .presentationDetents([.large])
        .presentationBackground(palette.canvas)
        .themed()
        .onAppear { lyrics.show(for: player.snapshot.current) }
        .onChange(of: player.snapshot.current?.key) { _, _ in
            lyrics.show(for: player.snapshot.current)
        }
    }

    @ViewBuilder private var content: some View {
        switch lyrics.view {
        case .loading:
            LoadingRow(label: Strings.Playback.Lyrics.Loading.status)
                .accessibilityIdentifier("lyrics-loading")
        case .error:
            VStack(spacing: Tokens.Spacing.md) {
                Text(Strings.Playback.Lyrics.Load.failed)
                    .textStyle(.body)
                    .foregroundStyle(palette.textSecondary)
                ActionButton(Strings.Common.Retry.action, action: .playerUiLyricsRetry) {
                    lyrics.retry()
                }
                .buttonStyle(PillButtonStyle(kind: .secondary))
            }
            .accessibilityIdentifier("lyrics-error")
        case .unavailable:
            Text(Strings.Playback.Lyrics.Unavailable.empty)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
                .accessibilityIdentifier("lyrics-unavailable")
        case .synced:
            SyncedLyrics(lines: lyrics.loaded?.syncedLines ?? [])
        case .plain:
            ScrollView {
                Text(plainText)
                    .textStyle(.body)
                    .foregroundStyle(palette.textPrimary)
                    .lineSpacing(Tokens.Spacing.xs)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(Tokens.Spacing._2xl)
                LyricsCredits(lyrics: lyrics.loaded)
                    .padding(.horizontal, Tokens.Spacing._2xl)
            }
            .accessibilityIdentifier("lyrics-plain")
        }
    }

    private var plainText: String {
        (lyrics.loaded?.plain ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
    }
}

private struct SyncedLyrics: View {
    let lines: [SyncedLine]

    @Environment(PlayerController.self) private var player
    @Environment(LyricsModel.self) private var lyrics
    @Environment(\.palette) private var palette
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        let active = lyrics.activeLine(positionMs: player.snapshot.positionMs)
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) {
                    ForEach(Array(lines.enumerated()), id: \.offset) { index, line in
                        ActionButton(.playerUiLyricsSeekLine) {
                            player.seek(toMs: line.milliseconds)
                        } label: {
                            Text(line.text)
                                .textStyle(.title)
                                .foregroundStyle(
                                    index == active ? palette.textPrimary : palette.textTertiary
                                )
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(.vertical, Tokens.Spacing.sm)
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .id(index)
                        .accessibilityLabel(line.accessibilityLabel)
                        .accessibilityHint(Strings.Playback.Lyrics.Line.Seek.hint)
                        .accessibilityAddTraits(index == active ? .isSelected : [])
                    }
                    LyricsCredits(lyrics: lyrics.loaded)
                }
                .padding(.horizontal, Tokens.Spacing._2xl)
            }
            .onChange(of: active) { _, line in
                guard line >= 0 else { return }
                if reduceMotion {
                    proxy.scrollTo(line, anchor: .center)
                } else {
                    withAnimation { proxy.scrollTo(line, anchor: .center) }
                }
            }
        }
        .accessibilityIdentifier("lyrics-synced")
    }
}

private struct LyricsCredits: View {
    let lyrics: Lyrics?

    @Environment(\.palette) private var palette

    var body: some View {
        if let lyrics, !lyrics.writers.isEmpty || !lyrics.copyright.isEmpty {
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                if !lyrics.writers.isEmpty {
                    Text(
                        Strings.Playback.Lyrics.Credits.Writers.body(
                            writers: lyrics.writers.joined(separator: ", ")))
                }
                if !lyrics.copyright.isEmpty {
                    Text(lyrics.copyright)
                }
            }
            .textStyle(.caption)
            .foregroundStyle(palette.textTertiary)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.vertical, Tokens.Spacing.lg)
            .accessibilityIdentifier("lyrics-credits")
        }
    }
}
