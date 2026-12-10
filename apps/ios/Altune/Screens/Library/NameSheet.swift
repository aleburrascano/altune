import AltuneLibrary
import SwiftUI

/// Asks for a playlist's name, to make one or to rename one. `onSubmit` returns what went wrong,
/// or nil when it worked; on a failure the sheet stays open with what was typed.
struct NameSheet: View {
    let title: String
    let initial: String
    let submitLabel: String
    let onSubmit: (String) async -> String?

    @State private var name: String
    @State private var failure: String?
    @State private var isWorking = false

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette
    @FocusState private var isFocused: Bool

    init(
        title: String,
        initial: String,
        submitLabel: String,
        onSubmit: @escaping (String) async -> String?
    ) {
        self.title = title
        self.initial = initial
        self.submitLabel = submitLabel
        self.onSubmit = onSubmit
        _name = State(initialValue: initial)
    }

    private var check: NameCheck {
        PlaylistRules.checkName(name, current: initial.isEmpty ? nil : initial)
    }

    private var hint: String? {
        guard !name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty,
            case .problem(let problem) = check
        else { return nil }
        return problem
    }

    var body: some View {
        NavigationStack {
            VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                TextField("Playlist name", text: $name)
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
                if let message = failure ?? hint {
                    Text(message)
                        .textStyle(.label)
                        .foregroundStyle(failure == nil ? palette.textSecondary : palette.danger)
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
                    Button("Cancel") { dismiss() }.disabled(isWorking)
                }
                ToolbarItem(placement: .confirmationAction) {
                    if isWorking {
                        ProgressView()
                    } else {
                        Button(submitLabel, action: submit)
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
        guard check.isValid, !isWorking else { return }
        isWorking = true
        failure = nil
        Task {
            failure = await onSubmit(name)
            isWorking = false
            if failure == nil { dismiss() }
        }
    }
}
