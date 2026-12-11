import AltuneIcons
import SwiftUI

struct PlayControls: View {
    let isLoading: Bool
    let onPlayAll: () -> Void
    let onShuffle: () -> Void

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            Button(action: onPlayAll) {
                Label("Play all", systemImage: Icon.play.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .primary))
            .accessibilityIdentifier("play-all")
            Button(action: onShuffle) {
                Label("Shuffle", systemImage: Icon.shuffle.systemName)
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
