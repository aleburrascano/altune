import AltuneIcons
import AltuneLibrary
import AltuneOffline
import AltuneStrings
import AltuneTelemetry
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
    let onTap: @MainActor () -> Void
    @ViewBuilder let menuItems: MenuItems

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: 0) {
            ActionButton(.libraryBrowseTrackTap, perform: onTap) { label }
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
                .accessibilityLabel(Strings.Library.Track.Working.label(title: track.title))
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
            .accessibilityLabel(Strings.Library.Track.More.label(title: track.title))
            .accessibilityIdentifier("track-menu-\(track.title)")
        }
    }
}

struct TrackLinks {
    let scope: TrackScope
    let onOpen: @MainActor (LibraryRoute) -> Void
}

struct TrackMenuItems: View {
    struct Removal {
        let name: ActionName
        let title: String
        let icon: Icon
        let action: @MainActor () -> Void
    }

    let track: LibraryEntry
    let among: [LibraryEntry]
    let playback: PlaybackActions
    let actions: TrackActions
    var onSelect: (@MainActor () -> Void)?
    var onAddToPlaylist: (@MainActor () -> Void)?
    var onSetTrackNumber: (@MainActor () -> Void)?
    var onShowDetails: (@MainActor () -> Void)?
    var links: TrackLinks?
    var move: Move?
    let removal: Removal

    struct Move {
        let canMoveUp: Bool
        let canMoveDown: Bool
        let perform: @MainActor (Int) -> Void
    }

    @Environment(\.offline) private var offline

    var body: some View {
        if track.status == .ready {
            ActionButton(.libraryBrowseTrackPlay) {
                playback.play(track, in: among)
            } label: {
                Label(Strings.Library.Track.Play.action, systemImage: Icon.play.systemName)
            }
            ActionButton(.libraryBrowseTrackQueue) {
                playback.addToQueue([track])
            } label: {
                Label(Strings.Library.Queue.Last.action, systemImage: Icon.addToQueue.systemName)
            }
        }
        if let onAddToPlaylist {
            ActionButton(.playlistsPickerOpen, perform: onAddToPlaylist) {
                Label(Strings.Library.AddToPlaylist.action, systemImage: Icon.addCircle.systemName)
            }
        }
        if let onShowDetails {
            ActionButton(.libraryBrowseTrackDetailsOpen, perform: onShowDetails) {
                Label(Strings.Library.Track.Details.action, systemImage: Icon.track.systemName)
            }
        }
        if let links {
            if let link = track.albumLink(outside: links.scope) {
                ActionButton(.libraryBrowseTrackAlbumOpen) {
                    links.onOpen(.album(GroupTarget(link)))
                } label: {
                    Label(Strings.Library.Track.Album.action, systemImage: Icon.album.systemName)
                }
            }
            if let link = track.artistLink(outside: links.scope) {
                ActionButton(.libraryBrowseTrackArtistOpen) {
                    links.onOpen(.artist(GroupTarget(link)))
                } label: {
                    Label(Strings.Library.Track.Artist.action, systemImage: Icon.artist.systemName)
                }
            }
        }
        if track.status == .ready, let offline {
            let display = offline.display(for: track.id)
            ActionButton(.libraryBrowseTrackOffline) {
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
            ActionButton(.librarySelectionBegin, perform: onSelect) {
                Label(Strings.Library.Select.action, systemImage: Icon.checkCircle.systemName)
            }
        }
        if track.status == .failed {
            ActionButton(.libraryBrowseTrackRetry) {
                Task { await actions.retry(track) }
            } label: {
                Label(Strings.Library.Track.Retry.action, systemImage: Icon.retry.systemName)
            }
        }
        if track.status == .ready {
            ActionButton(.libraryBrowseTrackReacquire) {
                Task { await actions.reacquire(track) }
            } label: {
                Label(Strings.Library.Track.Reacquire.action, systemImage: Icon.retry.systemName)
            }
        }
        if let onSetTrackNumber {
            ActionButton(.libraryBrowseTrackNumberSet, perform: onSetTrackNumber) {
                Label(Strings.Library.Track.Number.action, systemImage: Icon.rename.systemName)
            }
        }
        if let move {
            let moveUp: @MainActor () -> Void = { move.perform(-1) }
            let moveDown: @MainActor () -> Void = { move.perform(1) }
            if move.canMoveUp {
                ActionButton(.playlistsTrackReorder, perform: moveUp) {
                    Label(
                        Strings.Library.Playlist.MoveUp.action,
                        systemImage: Icon.chevronUp.systemName)
                }
            }
            if move.canMoveDown {
                ActionButton(.playlistsTrackReorder, perform: moveDown) {
                    Label(
                        Strings.Library.Playlist.MoveDown.action,
                        systemImage: Icon.chevronDown.systemName)
                }
            }
        }
        ActionButton(removal.name, role: .destructive, perform: removal.action) {
            Label(removal.title, systemImage: removal.icon.systemName)
        }
    }
}
