import AltuneLibrary
import AltuneShared
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct NameSheet: View {
    let title: String
    let initial: String
    let submitLabel: String
    let action: ActionName
    let onSubmit: (String) async -> String?

    @State private var name: String
    @State private var submission = ActionState<String>.idle

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette
    @FocusState private var isFocused: Bool

    init(
        title: String,
        initial: String,
        submitLabel: String,
        action: ActionName,
        onSubmit: @escaping (String) async -> String?
    ) {
        self.title = title
        self.initial = initial
        self.submitLabel = submitLabel
        self.action = action
        self.onSubmit = onSubmit
        _name = State(initialValue: initial)
    }

    private var check: NameCheck {
        PlaylistRules.checkName(name, current: initial.isEmpty ? nil : initial)
    }

    private var hint: String? {
        guard !name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty,
            name != initial,
            case .problem(let problem) = check
        else { return nil }
        return problem
    }

    var body: some View {
        NavigationStack {
            VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                TextField(Strings.Library.Name.Field.title, text: $name)
                    .textStyle(.body)
                    .foregroundStyle(palette.textPrimary)
                    .submitLabel(.done)
                    .focused($isFocused)
                    .onSubmit(submit)
                    .padding(.horizontal, Tokens.Spacing.md)
                    .frame(minHeight: Tokens.Size.minInteractiveHeight)
                    .background(palette.surface, in: shape)
                    .overlay(shape.stroke(isFocused ? palette.accent : palette.border))
                    .accessibilityIdentifier("playlist-name-field")
                if let message = submission.failure ?? hint {
                    Text(message)
                        .textStyle(.label)
                        .foregroundStyle(
                            submission.failure == nil ? palette.textSecondary : palette.danger
                        )
                        .fixedSize(horizontal: false, vertical: true)
                }
                Spacer(minLength: 0)
            }
            .padding(Tokens.Spacing.lg)
            .background(palette.canvas)
            .navigationTitle(title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    ActionButton(Strings.Common.Cancel.action, action: .playlistsNameCancel) {
                        dismiss()
                    }
                    .disabled(submission.isRunning)
                }
                ToolbarItem(placement: .confirmationAction) {
                    if submission.isRunning {
                        ProgressView()
                    } else {
                        ActionButton(submitLabel, action: action, perform: submit)
                            .disabled(!check.isValid)
                            .accessibilityIdentifier("playlist-name-submit")
                    }
                }
            }
        }
        .presentationDetents([.medium])
        .onAppear { isFocused = true }
    }

    private var shape: RoundedRectangle {
        RoundedRectangle(cornerRadius: Tokens.Radius.md, style: .continuous)
    }

    private func submit() {
        guard check.isValid, !submission.isRunning else { return }
        submission = .running
        Task {
            submission = ActionState(endedWith: await onSubmit(name))
            if submission == .idle { dismiss() }
        }
    }
}
