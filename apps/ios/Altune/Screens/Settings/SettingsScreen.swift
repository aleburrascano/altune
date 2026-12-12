import AltuneIcons
import AltuneLibrary
import AltuneOffline
import AltunePlayerWiring
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct SettingsScreen: View {
    let email: String?
    let signOutMessage: String?
    let maintenance: MaintenanceModel
    let onSignOut: @MainActor @Sendable () -> Void

    @Environment(\.palette) private var palette
    @Environment(\.offline) private var offline
    @Environment(\.telemetry) private var telemetry
    @State private var isConfirmingSignOut = false
    @State private var isConfirmingClear: Bool
    @State private var isConfirmingRemoveDownloads: Bool

    init(
        email: String?,
        signOutMessage: String?,
        maintenance: MaintenanceModel,
        isConfirmingClear: Bool = false,
        isConfirmingRemoveDownloads: Bool = false,
        onSignOut: @escaping @MainActor @Sendable () -> Void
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
        return Strings.Settings.Version.title(version: version as? String ?? "")
    }

    var body: some View {
        ScreenScaffold(title: Strings.Settings.Screen.title) {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.xl) {
                    SettingsCard(label: Strings.Settings.Account.title) {
                        SettingsRow(
                            icon: Icon.account,
                            label: email ?? Strings.Settings.Account.SignedOut.body,
                            detail: Strings.Settings.Account.SignedIn.body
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
                Strings.Account.SignOut.confirm, isPresented: $isConfirmingSignOut,
                titleVisibility: .visible
            ) {
                ActionButton(
                    Strings.Account.SignOut.action, action: .settingsSignOutTap,
                    role: .destructive, perform: onSignOut)
            }
        }
        .confirmationDialog(
            Strings.Settings.ClearHistory.Sheet.title, isPresented: $isConfirmingClear,
            titleVisibility: .visible
        ) {
            JourneyActionButton(
                begin: { ClientEvent.beginClearHistoryConfirmed(env: $0) },
                role: .destructive,
                perform: { journey in
                    telemetry.perform(.settingsClearHistoryConfirm)
                    Task {
                        let report = await maintenance.clearSearchHistory()
                        telemetry.record(SettingsEvents.historyCleared(journey, report: report))
                    }
                },
                label: { Text(Strings.Settings.ClearHistory.Sheet.action) })
            ActionButton(
                Strings.Common.Cancel.action, action: .settingsClearHistoryCancel, role: .cancel
            ) {}
        } message: {
            Text(Strings.Settings.ClearHistory.Sheet.body)
        }
        .confirmationDialog(
            Strings.Settings.Offline.RemoveAll.Confirm.title,
            isPresented: $isConfirmingRemoveDownloads,
            titleVisibility: .visible
        ) {
            JourneyActionButton(
                begin: { ClientEvent.beginRemoveDownloadsConfirmed(env: $0) },
                role: .destructive,
                perform: { journey in
                    Task {
                        guard let offline, let outcome = await offline.removeAll() else { return }
                        telemetry.record(
                            SettingsEvents.downloadsRemoved(
                                journey, matchesUsage: offline.removalMatchesUsage(outcome)))
                    }
                },
                label: { Text(Strings.Settings.Offline.RemoveAll.Confirm.action) })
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
        return SettingsCard(label: Strings.Settings.Library.title) {
            JourneyActionButton(
                begin: {
                    ClientEvent.beginBackfillTapped(env: $0, rerun: maintenance.backfillRuns > 0)
                },
                perform: { journey in
                    Task {
                        let report = await maintenance.backfillFeatured()
                        telemetry.record(SettingsEvents.backfilled(journey, report: report))
                    }
                },
                label: {
                    SettingsRow(
                        icon: Icon.featured,
                        label: Strings.Settings.Featured.action,
                        detail: state.message ?? Strings.Settings.Featured.Idle.body,
                        status: featuredStatus(state),
                        detailColor: state.isFailure ? palette.danger : nil,
                        isBusy: state.isRunning
                    )
                }
            )
            .buttonStyle(.plain)
            .disabled(state.isRunning)
            .accessibilityIdentifier("settings-backfill")
        }
    }

    private func featuredStatus(_ state: MaintenanceState) -> String? {
        if state.isFailure { return Strings.Settings.Featured.Retry.status }
        return state.isRunning ? nil : Strings.Settings.Featured.Run.status
    }

    private var dangerCard: some View {
        let history = maintenance.history
        return VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            SettingsCard(label: Strings.Settings.Danger.title) {
                removeDownloadsRow
                ActionButton(.settingsClearHistoryOpen) {
                    isConfirmingClear = true
                } label: {
                    SettingsRow(
                        icon: Icon.erase,
                        label: Strings.Settings.ClearHistory.action,
                        detail: history.message ?? Strings.Settings.ClearHistory.Idle.body,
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
                ActionButton(.settingsSignOutOpen, role: .destructive) {
                    isConfirmingSignOut = true
                } label: {
                    SettingsRow(
                        icon: Icon.signOut,
                        label: Strings.Account.SignOut.action,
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
