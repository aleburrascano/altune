import AltuneIcons
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct SearchBox: View {
    let prompt: String
    @Binding var text: String
    let onSubmit: () -> Void
    let onClear: @MainActor () -> Void
    var clearAction = ActionName.discoverQueryClear

    @Environment(\.palette) private var palette
    @FocusState private var isFocused: Bool

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            Image(systemName: Icon.search.systemName)
                .foregroundStyle(palette.textSecondary)
                .accessibilityHidden(true)
            TextField(prompt, text: $text)
                .textStyle(.body)
                .foregroundStyle(palette.textPrimary)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .submitLabel(.search)
                .focused($isFocused)
                .onSubmit(onSubmit)
                .accessibilityIdentifier("search-field")
            if !text.isEmpty {
                IconButton(
                    name: clearAction,
                    icon: Icon.cancelCircleFilled,
                    label: Strings.Search.Query.Clear.label,
                    action: onClear
                )
            }
        }
        .padding(.leading, Tokens.Spacing.md)
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .background(palette.surface, in: shape)
        .overlay(shape.stroke(isFocused ? palette.accent : palette.border, lineWidth: lineWidth))
    }

    private var shape: RoundedRectangle {
        RoundedRectangle(cornerRadius: Tokens.Radius.md, style: .continuous)
    }

    private var lineWidth: CGFloat {
        isFocused ? Tokens.BorderWidth.emphasis : 1
    }
}
