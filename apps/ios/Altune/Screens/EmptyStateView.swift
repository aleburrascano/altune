import AltuneIcons
import AltuneTelemetry
import SwiftUI

struct EmptyStateView: View {
    let icon: Icon
    let title: String
    let message: String
    var actionTitle: String?
    var actionName: ActionName?
    var action: (@MainActor () -> Void)?

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.md) {
            Image(systemName: icon.systemName)
                .font(.largeTitle)
                .foregroundStyle(palette.textSecondary)
                .accessibilityHidden(true)
            Text(title)
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.isHeader)
            Text(message)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
                .multilineTextAlignment(.center)
            if let actionTitle, let actionName, let action {
                ActionButton(actionTitle, action: actionName, perform: action)
                    .textStyle(.bodyStrong)
                    .frame(minHeight: Tokens.Size.minInteractiveHeight)
            }
        }
        .padding(Tokens.Spacing._2xl)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}
