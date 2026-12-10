import SwiftUI

struct SettingsScreen: View {
    let email: String?
    let signOutMessage: String?
    let onSignOut: () -> Void

    @Environment(\.palette) private var palette
    @State private var confirmingSignOut = false

    private var versionLabel: String {
        let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString")
        return "Altune \(version as? String ?? "")"
    }

    var body: some View {
        ScreenScaffold(title: "Settings") {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.xl) {
                    card {
                        row(
                            systemImage: "person.crop.circle",
                            label: email ?? "Not signed in",
                            detail: "Account",
                            tint: palette.accentText,
                            labelColor: palette.textPrimary
                        )
                    }
                    signOutSection
                    Text(versionLabel)
                        .textStyle(.label)
                        .foregroundStyle(palette.textSecondary)
                        .frame(maxWidth: .infinity)
                        .padding(.top, Tokens.Spacing._2xl)
                }
                .padding(.top, Tokens.Spacing.md)
                .padding(.bottom, Tokens.Spacing._3xl)
            }
            .scrollBounceBehavior(.basedOnSize)
        }
        .confirmationDialog("Sign out of Altune?", isPresented: $confirmingSignOut) {
            Button("Sign out", role: .destructive, action: onSignOut)
        }
    }

    private var signOutSection: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            card {
                Button(role: .destructive) {
                    confirmingSignOut = true
                } label: {
                    row(
                        systemImage: "rectangle.portrait.and.arrow.right",
                        label: "Sign out",
                        detail: nil,
                        tint: palette.danger,
                        labelColor: palette.danger
                    )
                }
                .buttonStyle(.plain)
            }
            if let signOutMessage {
                Text(signOutMessage)
                    .textStyle(.label)
                    .foregroundStyle(palette.danger)
                    .padding(.horizontal, Tokens.Spacing.xs)
            }
        }
    }

    private func card<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        content()
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(palette.surface, in: RoundedRectangle(cornerRadius: Tokens.Radius.lg))
            .overlay(
                RoundedRectangle(cornerRadius: Tokens.Radius.lg)
                    .stroke(palette.border)
            )
    }

    private func row(
        systemImage: String,
        label: String,
        detail: String?,
        tint: Color,
        labelColor: Color
    ) -> some View {
        HStack(spacing: Tokens.Spacing.md) {
            Image(systemName: systemImage)
                .font(.title3)
                .foregroundStyle(tint)
                .frame(width: Tokens.Spacing._2xl)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text(label)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(labelColor)
                if let detail {
                    Text(detail)
                        .textStyle(.label)
                        .foregroundStyle(palette.textSecondary)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, Tokens.Spacing.md)
        .padding(.vertical, Tokens.Spacing.sm)
        .frame(minHeight: Tokens.Size.minInteractiveHeight + Tokens.Spacing.sm)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}
