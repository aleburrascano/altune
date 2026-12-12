import AltuneIcons
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct PlayControls: View {
    let isLoading: Bool
    let onPlayAll: @MainActor () -> Void
    let onShuffle: @MainActor () -> Void

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            ActionButton(.libraryBrowsePlayAll, perform: onPlayAll) {
                Label(Strings.Library.PlayAll.action, systemImage: Icon.play.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .primary))
            .accessibilityIdentifier("play-all")
            ActionButton(.libraryBrowseShuffle, perform: onShuffle) {
                Label(Strings.Library.Shuffle.action, systemImage: Icon.shuffle.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityIdentifier("shuffle")
            if isLoading {
                ProgressView()
            }
        }
        .disabled(isLoading)
    }
}
