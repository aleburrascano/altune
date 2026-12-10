import AltunePlayback
import SwiftUI

/// Playback speed and the sleep timer, as the Expo player's options sheet offers them.
struct PlayerOptionsSheet: View {
    @Environment(PlayerController.self) private var player
    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let snapshot = player.snapshot
        NavigationStack {
            List {
                Section {
                    ForEach(PlaybackRate.options, id: \.self) { rate in
                        choice(
                            PlaybackRate.label(rate), isSelected: snapshot.rate == rate,
                            id: "player-rate-\(rate)"
                        ) {
                            player.setRate(rate)
                        }
                    }
                } header: {
                    SectionLabel("Playback speed")
                }
                Section {
                    ForEach(SleepRules.minuteOptions, id: \.self) { minutes in
                        choice(
                            "\(minutes) minutes", isSelected: false, id: "player-sleep-\(minutes)"
                        ) {
                            player.startSleep(minutes: minutes)
                        }
                    }
                    if snapshot.sleepMinutesLeft != nil {
                        Button("Turn off sleep timer", role: .destructive) { player.cancelSleep() }
                            .frame(minHeight: Tokens.Size.touchTarget)
                            .listRowBackground(palette.canvas)
                            .accessibilityIdentifier("player-sleep-off")
                    }
                } header: {
                    SectionLabel("Sleep timer")
                } footer: {
                    if let text = SleepRules.subtitle(minutesLeft: snapshot.sleepMinutesLeft) {
                        Text(text)
                            .textStyle(.label)
                            .foregroundStyle(palette.textSecondary)
                    }
                }
            }
            .listStyle(.plain)
            .scrollContentBackground(.hidden)
            .background(palette.canvas)
            .navigationTitle("Player options")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Done") { dismiss() }
                        .accessibilityIdentifier("player-options-close")
                }
            }
        }
        .presentationDetents([.medium, .large])
        .presentationBackground(palette.canvas)
        .themed()
    }

    private func choice(
        _ title: String,
        isSelected: Bool,
        id: String,
        action: @escaping () -> Void
    ) -> some View {
        Button(action: action) {
            HStack {
                Text(title)
                    .textStyle(.body)
                    .foregroundStyle(palette.textPrimary)
                Spacer()
                if isSelected {
                    Image(systemName: "checkmark")
                        .foregroundStyle(palette.accentText)
                        .accessibilityHidden(true)
                }
            }
            .frame(minHeight: Tokens.Size.touchTarget)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .listRowBackground(palette.canvas)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
        .accessibilityIdentifier(id)
    }
}
