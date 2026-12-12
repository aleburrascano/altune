import AltuneIcons
import AltunePlayback
import AltunePlayerWiring
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct QueueSheet: View {
    private static let artworkSize: CGFloat = 40
    private static let nowPlayingArtwork: CGFloat = 48

    @Environment(PlayerController.self) private var player
    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss
    @State private var confirmingClear = false

    var body: some View {
        let snapshot = player.snapshot
        NavigationStack {
            List {
                if let current = snapshot.current {
                    Section {
                        nowPlaying(current)
                    }
                }
                upNext(snapshot)
            }
            .listStyle(.plain)
            .scrollContentBackground(.hidden)
            .background(palette.canvas)
            .navigationTitle(Strings.Playback.Queue.Sheet.title)
            .navigationBarTitleDisplayMode(.inline)
            .screenView(.queue)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    if !snapshot.upNext.isEmpty {
                        ActionButton(
                            Strings.Playback.Queue.Clear.action, action: .queueClear,
                            role: .destructive
                        ) {
                            confirmingClear = true
                        }
                        .accessibilityIdentifier("queue-clear")
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    ActionButton(Strings.Playback.Sheet.Done.action, action: .queueSheetClose) {
                        dismiss()
                    }
                    .accessibilityIdentifier("queue-close")
                }
            }
            .confirmationDialog(
                Strings.Playback.Queue.Clear.confirm, isPresented: $confirmingClear,
                titleVisibility: .visible
            ) {
                ActionButton(
                    Strings.Playback.Queue.ClearAll.action, action: .queueClearAll,
                    role: .destructive
                ) {
                    clear(snapshot)
                }
            }
        }
        .presentationDetents([.medium, .large])
        .presentationBackground(palette.canvas)
        .themed()
    }

    private func nowPlaying(_ track: QueueTrack) -> some View {
        HStack(spacing: Tokens.Spacing.md) {
            Artwork(url: track.artworkURL, size: Self.nowPlayingArtwork)
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(Strings.Playback.NowPlaying.Section.title)
                    .textStyle(.overline)
                    .foregroundStyle(palette.accentText)
                Text(track.title)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                Text(track.artist)
                    .textStyle(.caption)
                    .foregroundStyle(palette.textSecondary)
                    .lineLimit(1)
            }
            Spacer(minLength: 0)
            Text(PlaybackDisplay.length(seconds: track.durationSeconds))
                .textStyle(.caption)
                .foregroundStyle(palette.textTertiary)
        }
        .padding(Tokens.Spacing.md)
        .background(palette.surface, in: RoundedRectangle(cornerRadius: Tokens.Radius.md))
        .listRowBackground(palette.canvas)
        .listRowSeparator(.hidden)
        .accessibilityElement(children: .combine)
        .accessibilityLabel(
            Strings.Playback.NowPlaying.Described.label(title: track.title, artist: track.artist))
    }

    @ViewBuilder private func upNext(_ snapshot: PlayerSnapshot) -> some View {
        let upcoming = snapshot.upNext
        Section {
            if upcoming.isEmpty {
                Text(Strings.Playback.Queue.Upcoming.empty)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .frame(maxWidth: .infinity)
                    .listRowBackground(palette.canvas)
                    .listRowSeparator(.hidden)
            }
            ForEach(upcoming) { item in
                row(item, snapshot: snapshot)
            }
        } header: {
            if !upcoming.isEmpty {
                SectionLabel(QueueMenu.upNextLabel(count: upcoming.count))
            }
        }
    }

    private func row(_ item: QueueEntry, snapshot: PlayerSnapshot) -> some View {
        HStack(spacing: Tokens.Spacing.sm) {
            ActionButton(.queueItemPlay) {
                player.jump(to: item.index)
            } label: {
                HStack(spacing: Tokens.Spacing.sm) {
                    TrackLine(track: item.track, artworkSize: Self.artworkSize)
                    Text(PlaybackDisplay.length(seconds: item.track.durationSeconds))
                        .textStyle(.caption)
                        .foregroundStyle(palette.textTertiary)
                }
                .frame(minHeight: Tokens.Size.touchTarget)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(
                Strings.Playback.Queue.Row.label(
                    title: item.track.title, artist: item.track.artist)
            )
            .accessibilityHint(Strings.Playback.Queue.Row.hint)
            menu(for: item, snapshot: snapshot)
        }
        .listRowBackground(palette.canvas)
        .listRowSeparator(.hidden)
        .swipeActions(edge: .trailing, allowsFullSwipe: true) {
            ActionButton(
                Strings.Playback.Queue.Remove.action, action: .queueItemRemove, role: .destructive
            ) {
                player.removeEntry(at: item.index)
            }
        }
    }

    private func menu(for item: QueueEntry, snapshot: PlayerSnapshot) -> some View {
        let actions = QueueMenu.actions(
            queueIndex: item.index, currentIndex: snapshot.currentIndex,
            queueLength: snapshot.queue.count)
        return Menu {
            ForEach(actions, id: \.self) { action in
                ActionButton(
                    QueueMenu.title(action),
                    action: action.catalogAction,
                    role: action == .remove ? .destructive : nil
                ) {
                    apply(action, to: item.index, snapshot: snapshot)
                }
            }
        } label: {
            Image(systemName: Icon.more.systemName)
                .foregroundStyle(palette.textSecondary)
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .contentShape(Rectangle())
        }
        .accessibilityLabel(Strings.Playback.Queue.Options.label(title: item.track.title))
    }

    private func apply(_ action: QueueMenu.Action, to index: Int, snapshot: PlayerSnapshot) {
        guard
            let target = QueueMenu.destination(
                of: action, queueIndex: index, currentIndex: snapshot.currentIndex)
        else {
            player.removeEntry(at: index)
            return
        }
        player.moveEntry(from: index, to: target)
    }

    private func clear(_ snapshot: PlayerSnapshot) {
        let upcoming = QueueMenu.upcomingIndices(
            currentIndex: snapshot.currentIndex, queueLength: snapshot.queue.count)
        for index in upcoming {
            player.removeEntry(at: index)
        }
    }
}
