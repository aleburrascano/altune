import AltuneIcons
import AltuneLibrary
import AltuneOffline
import SwiftUI

struct TrackRow<MenuItems: View>: View {
    static var artworkSize: CGFloat { 56 }

    enum Mode: Equatable {
        case browsing
        case choosing(isChosen: Bool)
    }

    let track: LibraryEntry
    let mode: Mode
    let isBusy: Bool
    let onTap: () -> Void
    @ViewBuilder let menuItems: MenuItems

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: 0) {
            Button(action: onTap) { label }
                .buttonStyle(.plain)
                .accessibilityIdentifier("track-\(track.title)")
                .accessibilityAddTraits(isChosen ? .isSelected : [])
            trailing
        }
        .padding(.vertical, Tokens.Spacing.xs)
    }

    private var isChosen: Bool {
        mode == .choosing(isChosen: true)
    }

    private var label: some View {
        HStack(spacing: Tokens.Spacing.md) {
            if case .choosing(let isChosen) = mode {
                Image(systemName: (isChosen ? Icon.checkCircleFilled : Icon.circle).systemName)
                    .font(.system(size: 22))
                    .foregroundStyle(isChosen ? palette.accentText : palette.textSecondary)
                    .accessibilityHidden(true)
            }
            Artwork(url: track.artworkURL, size: Self.artworkSize)
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(track.title)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                Text(LibraryDisplay.line(track))
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .lineLimit(1)
                status
            }
            Spacer(minLength: 0)
            SavedGlyphView(trackID: track.id)
        }
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder private var status: some View {
        if track.status != .ready {
            HStack(spacing: Tokens.Spacing.xs) {
                if track.status == .pending {
                    ProgressView().controlSize(.mini)
                }
                Text(track.status.text)
                    .textStyle(.caption)
                    .foregroundStyle(
                        track.status == .failed ? palette.danger : palette.textSecondary)
            }
        }
    }

    @ViewBuilder private var trailing: some View {
        if isBusy {
            ProgressView()
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .accessibilityLabel("Working on \(track.title)")
        } else if mode == .browsing {
            Menu {
                menuItems
            } label: {
                Image(systemName: Icon.more.systemName)
                    .font(.system(size: 18))
                    .foregroundStyle(palette.textSecondary)
                    .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                    .contentShape(Rectangle())
            }
            .accessibilityLabel("More actions for \(track.title)")
            .accessibilityIdentifier("track-menu-\(track.title)")
        }
    }
}

struct TrackMenuItems: View {
    struct Removal {
        let title: String
        let icon: Icon
        let action: () -> Void
    }

    let track: LibraryEntry
    let among: [LibraryEntry]
    let playback: PlaybackActions
    let actions: TrackActions
    var onSelect: (() -> Void)?
    var onAddToPlaylist: (() -> Void)?
    let removal: Removal

    @Environment(\.offline) private var offline

    var body: some View {
        if track.status == .ready {
            Button {
                playback.play(track, in: among)
            } label: {
                Label("Play", systemImage: Icon.play.systemName)
            }
            Button {
                playback.addToQueue([track])
            } label: {
                Label("Add to queue", systemImage: Icon.addToQueue.systemName)
            }
        }
        if let onAddToPlaylist {
            Button(action: onAddToPlaylist) {
                Label("Add to playlist", systemImage: Icon.addCircle.systemName)
            }
        }
        if track.status == .ready, let offline {
            let display = offline.display(for: track.id)
            Button {
                offline.toggle(track.id)
            } label: {
                Label(
                    display.menuLabel,
                    systemImage: (display.menuAction == .save ? Icon.download : Icon.cancelCircle)
                        .systemName)
            }
            .accessibilityIdentifier("track-offline-\(track.title)")
        }
        if let onSelect {
            Button(action: onSelect) {
                Label("Select", systemImage: Icon.checkCircle.systemName)
            }
        }
        if track.status == .failed {
            Button {
                Task { await actions.retry(track) }
            } label: {
                Label("Retry download", systemImage: Icon.retry.systemName)
            }
        }
        Button(role: .destructive, action: removal.action) {
            Label(removal.title, systemImage: removal.icon.systemName)
        }
    }
}
