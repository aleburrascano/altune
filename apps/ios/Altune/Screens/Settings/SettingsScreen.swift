import AltuneLibrary
import AltuneOffline
import SwiftUI

struct SettingsScreen: View {
    let email: String?
    let signOutMessage: String?
    let maintenance: MaintenanceModel
    let onSignOut: () -> Void

    @Environment(\.palette) private var palette
    @Environment(\.offline) private var offline
    @State private var isConfirmingSignOut = false
    @State private var isConfirmingClear: Bool
    @State private var isConfirmingRemoveDownloads: Bool

    init(
        email: String?,
        signOutMessage: String?,
        maintenance: MaintenanceModel,
        isConfirmingClear: Bool = false,
        isConfirmingRemoveDownloads: Bool = false,
        onSignOut: @escaping () -> Void
    ) {
        self.email = email
        self.signOutMessage = signOutMessage
        self.maintenance = maintenance
        self.onSignOut = onSignOut
        _isConfirmingClear = State(initialValue: isConfirmingClear)
        _isConfirmingRemoveDownloads = State(initialValue: isConfirmingRemoveDownloads)
    }

    private var versionLabel: String {
        let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString")
        return "Altune \(version as? String ?? "")"
    }

    var body: some View {
        ScreenScaffold(title: "Settings") {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.xl) {
                    SettingsCard(label: "Account") {
                        SettingsRow(
                            systemImage: "person.crop.circle",
                            label: email ?? "Not signed in",
                            detail: "Signed in"
                        )
                    }
                    AppearanceCard()
                    if let offline {
                        DownloadsCard(offline: offline)
                    }
                    libraryCard
                    dangerCard
                    Text(versionLabel)
                        .textStyle(.label)
                        .foregroundStyle(palette.textSecondary)
                        .frame(maxWidth: .infinity)
                        .padding(.top, Tokens.Spacing._2xl)
                        .accessibilityIdentifier("app-version")
                }
                .padding(.top, Tokens.Spacing.md)
                .padding(.bottom, Tokens.Spacing._3xl)
            }
            .scrollBounceBehavior(.basedOnSize)
            .confirmationDialog(
                "Sign out of Altune?", isPresented: $isConfirmingSignOut,
                titleVisibility: .visible
            ) {
                Button("Sign out", role: .destructive, action: onSignOut)
            }
        }
        .confirmationDialog(
            "Clear your search history?", isPresented: $isConfirmingClear,
            titleVisibility: .visible
        ) {
            Button("Clear history", role: .destructive) {
                Task { await maintenance.clearSearchHistory() }
            }
        } message: {
            Text("Your recent searches are deleted. This cannot be undone.")
        }
        .confirmationDialog(
            "Remove all downloads?", isPresented: $isConfirmingRemoveDownloads,
            titleVisibility: .visible
        ) {
            Button("Remove", role: .destructive) {
                Task { await offline?.removeAll() }
            }
        } message: {
            Text(offline?.stats.removeConfirmBody ?? "")
        }
    }

    @ViewBuilder private var removeDownloadsRow: some View {
        if let offline, offline.stats.usage != .none {
            RemoveDownloadsRow(offline: offline) { isConfirmingRemoveDownloads = true }
            SettingsDivider()
        }
    }

    private var libraryCard: some View {
        let state = maintenance.backfill
        return SettingsCard(label: "Library") {
            Button {
                Task { await maintenance.backfillFeatured() }
            } label: {
                SettingsRow(
                    systemImage: "sparkles",
                    label: "Resolve featured artists",
                    detail: state.message
                        ?? "Finds the guest artists on tracks you saved earlier.",
                    status: state.isFailure ? "Retry" : (state.isRunning ? nil : "Run"),
                    detailColor: state.isFailure ? palette.danger : nil,
                    isBusy: state.isRunning
                )
            }
            .buttonStyle(.plain)
            .disabled(state.isRunning)
            .accessibilityIdentifier("settings-backfill")
        }
    }

    private var dangerCard: some View {
        let history = maintenance.history
        return VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            SettingsCard(label: "Danger zone") {
                removeDownloadsRow
                Button {
                    isConfirmingClear = true
                } label: {
                    SettingsRow(
                        systemImage: "eraser",
                        label: "Clear search history",
                        detail: history.message ?? "Deletes your recent searches.",
                        tint: palette.danger,
                        labelColor: palette.danger,
                        detailColor: history.isFailure ? palette.danger : nil,
                        isBusy: history.isRunning
                    )
                }
                .buttonStyle(.plain)
                .disabled(history.isRunning)
                .accessibilityIdentifier("settings-clear-history")
                SettingsDivider()
                Button(role: .destructive) {
                    isConfirmingSignOut = true
                } label: {
                    SettingsRow(
                        systemImage: "rectangle.portrait.and.arrow.right",
                        label: "Sign out",
                        tint: palette.danger,
                        labelColor: palette.danger
                    )
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("settings-sign-out")
            }
            if let signOutMessage {
                Text(signOutMessage)
                    .textStyle(.label)
                    .foregroundStyle(palette.danger)
                    .padding(.horizontal, Tokens.Spacing.xs)
            }
        }
    }
}
