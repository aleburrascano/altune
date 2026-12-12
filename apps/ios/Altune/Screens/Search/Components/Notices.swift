import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct ErrorNotice: View {
    let message: String
    var onRetry: (@MainActor () -> Void)?
    var retryAction: ActionName?

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            Text(message)
                .textStyle(.body)
                .foregroundStyle(palette.danger)
                .fixedSize(horizontal: false, vertical: true)
            if let onRetry {
                retryButton(onRetry)
                    .buttonStyle(PillButtonStyle(kind: .secondary))
            }
        }
        .accessibilityElement(children: .contain)
        .onAppear { AccessibilityNotification.Announcement(message).post() }
    }

    @ViewBuilder private func retryButton(_ onRetry: @escaping @MainActor () -> Void) -> some View {
        if let retryAction {
            ActionButton(Strings.Common.Retry.action, action: retryAction, perform: onRetry)
        } else {
            Button(Strings.Common.Retry.action, action: onRetry)
        }
    }
}

struct LoadingRow: View {
    let label: String

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.md) {
            ProgressView()
            Text(label)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
        }
        .frame(minHeight: Tokens.Size.touchTarget)
        .accessibilityElement(children: .combine)
    }
}

struct MutedText: View {
    let text: String

    @Environment(\.palette) private var palette

    init(_ text: String) {
        self.text = text
    }

    var body: some View {
        Text(text)
            .textStyle(.body)
            .foregroundStyle(palette.textSecondary)
            .fixedSize(horizontal: false, vertical: true)
    }
}

struct SectionTitle: View {
    let text: String

    @Environment(\.palette) private var palette

    init(_ text: String) {
        self.text = text
    }

    var body: some View {
        Text(text)
            .textStyle(.title)
            .foregroundStyle(palette.textPrimary)
            .accessibilityAddTraits(.isHeader)
    }
}

struct SectionLabel: View {
    let text: String

    @Environment(\.palette) private var palette

    init(_ text: String) {
        self.text = text
    }

    var body: some View {
        Text(text.uppercased())
            .textStyle(.overline)
            .foregroundStyle(palette.textSecondary)
            .accessibilityAddTraits(.isHeader)
    }
}

struct ActionMessages: View {
    let failure: String?
    let notice: String?

    @Environment(\.palette) private var palette

    var body: some View {
        if let failure {
            Text(failure)
                .textStyle(.label)
                .foregroundStyle(palette.danger)
                .fixedSize(horizontal: false, vertical: true)
        }
        if let notice {
            Text(notice)
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .fixedSize(horizontal: false, vertical: true)
        }
    }
}
