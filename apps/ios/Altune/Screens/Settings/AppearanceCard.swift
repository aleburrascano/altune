import AltuneLibrary
import SwiftUI

struct AppearanceCard: View {
    @Environment(\.appearance) private var appearance

    var body: some View {
        if let appearance {
            SettingsCard(label: "Appearance") {
                SettingsRow(systemImage: "circle.lefthalf.filled", label: "Theme")
                Picker(
                    "Theme",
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
                .padding(.horizontal, Tokens.Spacing.md)
                .padding(.bottom, Tokens.Spacing.md)
                .accessibilityIdentifier("settings-theme")
            }
        }
    }
}
