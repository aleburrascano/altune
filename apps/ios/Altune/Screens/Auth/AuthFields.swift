import AltuneIcons
import AltuneStrings
import AltuneTelemetry
import SwiftUI
import UIKit

enum AuthField: Hashable {
    case email
    case password
    case confirm
}

struct AuthTextField: View {
    enum Kind {
        case email
        case password
        case newPassword
    }

    let placeholder: String
    @Binding var text: String
    let kind: Kind
    let field: AuthField
    var focus: FocusState<AuthField?>.Binding
    var hasError = false
    var isDisabled = false
    var contentType: UITextContentType?
    var submitLabel = SubmitLabel.next
    let onReturn: () -> Void

    @Environment(\.palette) private var palette
    @State private var revealed = false

    private var isSecure: Bool {
        kind != .email
    }

    private var borderColor: Color {
        if hasError { return palette.danger }
        return focus.wrappedValue == field ? palette.accent : palette.border
    }

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            input
                .textStyle(.body)
                .foregroundStyle(palette.textPrimary)
                .focused(focus, equals: field)
                .submitLabel(submitLabel)
                .onSubmit(onReturn)
                .textContentType(resolvedContentType)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            if isSecure { revealButton }
        }
        .padding(.horizontal, Tokens.Spacing.md)
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .background(palette.surface, in: RoundedRectangle(cornerRadius: Tokens.Radius.md))
        .overlay(
            RoundedRectangle(cornerRadius: Tokens.Radius.md).stroke(borderColor)
        )
        .disabled(isDisabled)
    }

    private var resolvedContentType: UITextContentType? {
        #if DEBUG
            let environment = ProcessInfo.processInfo.environment
            if AppComposition.launchMode(environment: environment) != .live { return nil }
        #endif
        return contentType ?? defaultContentType
    }

    private var defaultContentType: UITextContentType {
        switch kind {
        case .email: return .emailAddress
        case .password: return .password
        case .newPassword: return .newPassword
        }
    }

    private var prompt: Text {
        Text(placeholder).foregroundStyle(palette.textSecondary)
    }

    @ViewBuilder private var input: some View {
        if isSecure && !revealed {
            SecureField(placeholder, text: $text, prompt: prompt)
        } else {
            TextField(placeholder, text: $text, prompt: prompt)
                .keyboardType(kind == .email ? .emailAddress : .default)
        }
    }

    private var revealButton: some View {
        ActionButton(.signInPasswordReveal) {
            revealed.toggle()
        } label: {
            Image(systemName: (revealed ? Icon.hide : Icon.show).systemName)
                .foregroundStyle(palette.textSecondary)
                .frame(minWidth: Tokens.Size.touchTarget, minHeight: Tokens.Size.touchTarget)
        }
        .accessibilityLabel(
            revealed
                ? Strings.Account.PasswordField.Hide.label
                : Strings.Account.PasswordField.Show.label)
    }
}

struct FieldError: View {
    let text: String

    @Environment(\.palette) private var palette

    var body: some View {
        Text(text)
            .textStyle(.label)
            .foregroundStyle(palette.danger)
            .fixedSize(horizontal: false, vertical: true)
    }
}

struct AuthBanner: View {
    enum Tone {
        case danger
        case info
    }

    private static let edgeWidth: CGFloat = 3

    let tone: Tone
    let text: String

    @Environment(\.palette) private var palette

    var body: some View {
        Text(text)
            .textStyle(.body)
            .foregroundStyle(palette.textPrimary)
            .fixedSize(horizontal: false, vertical: true)
            .padding(Tokens.Spacing.md)
            .padding(.leading, Self.edgeWidth)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(palette.surface)
            .overlay(alignment: .leading) {
                Rectangle()
                    .fill(tone == .danger ? palette.danger : palette.accent)
                    .frame(width: Self.edgeWidth)
            }
            .clipShape(RoundedRectangle(cornerRadius: Tokens.Radius.md))
            .accessibilityElement(children: .combine)
            .onAppear { AccessibilityNotification.Announcement(text).post() }
    }
}

struct AuthPrimaryLabel: View {
    let title: String
    let isLoading: Bool

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            if isLoading { ProgressView().tint(palette.onAccent) }
            Text(title)
        }
        .textStyle(.bodyStrong)
        .foregroundStyle(palette.onAccent)
        .frame(maxWidth: .infinity, minHeight: Tokens.Size.minInteractiveHeight)
        .background(palette.accent, in: RoundedRectangle(cornerRadius: Tokens.Radius.md))
    }
}

struct AuthPrimaryButton<Control: View>: View {
    let title: String
    var isLoading = false
    var isEnabled = true
    @ViewBuilder let control: (AuthPrimaryLabel) -> Control

    var body: some View {
        control(AuthPrimaryLabel(title: title, isLoading: isLoading))
            .disabled(!isEnabled || isLoading)
            .opacity(isEnabled && !isLoading ? 1 : Tokens.Opacity.disabled)
    }
}

struct AuthLinkLabel: View {
    let question: String?
    let action: String

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing._2xs) {
            if let question {
                Text(question).foregroundStyle(palette.textSecondary)
            }
            Text(action).foregroundStyle(palette.accentText)
        }
        .textStyle(.label)
        .frame(maxWidth: .infinity, minHeight: Tokens.Size.touchTarget)
    }
}

struct AuthLinkRow<Control: View>: View {
    var question: String?
    let action: String
    @ViewBuilder let control: (AuthLinkLabel) -> Control

    var body: some View {
        control(AuthLinkLabel(question: question, action: action))
            .accessibilityLabel([question, action].compactMap { $0 }.joined(separator: " "))
    }
}
