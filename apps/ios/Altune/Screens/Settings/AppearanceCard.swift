import AltuneIcons
import AltuneLibrary
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct AppearanceCard: View {
    @Environment(\.appearance) private var appearance

    var body: some View {
        if let appearance {
            SettingsCard(label: Strings.Settings.Appearance.title) {
                SettingsRow(icon: Icon.theme, label: Strings.Settings.Theme.title)
                Picker(
                    Strings.Settings.Theme.title,
                    selection: Binding(
                        get: { appearance.preference },
                        set: { appearance.select($0) }
                    )
                ) {
                    ForEach(AppearancePreference.allCases) { choice in
                        Text(choice.title).tag(choice)
                    }
                }
                .pickerStyle(.segmented)
                .onActionChange(of: appearance.preference, .settingsThemePick)
                .padding(.horizontal, Tokens.Spacing.md)
                .padding(.bottom, Tokens.Spacing.md)
                .accessibilityIdentifier("settings-theme")
            }
        }
    }
}
