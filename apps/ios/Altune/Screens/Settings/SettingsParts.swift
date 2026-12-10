import SwiftUI

/// A titled card of rows, as the Expo settings screen groups them.
struct SettingsCard<Content: View>: View {
    let label: String?
    @ViewBuilder let content: Content

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            if let label {
                SectionLabel(label)
                    .padding(.horizontal, Tokens.Spacing.xs)
            }
            VStack(alignment: .leading, spacing: 0) {
                content
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(palette.surface, in: RoundedRectangle(cornerRadius: Tokens.Radius.lg))
            .overlay(
                RoundedRectangle(cornerRadius: Tokens.Radius.lg)
                    .stroke(palette.border)
            )
        }
    }
}

struct SettingsRow: View {
    let systemImage: String
    let label: String
    var detail: String?
    var status: String?
    var tint: Color?
    var labelColor: Color?
    var detailColor: Color?
    var isBusy = false

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.md) {
            Image(systemName: systemImage)
                .font(.title3)
                .foregroundStyle(tint ?? palette.accentText)
                .frame(width: Tokens.Spacing._2xl)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text(label)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(labelColor ?? palette.textPrimary)
                if let detail {
                    Text(detail)
                        .textStyle(.label)
                        .foregroundStyle(detailColor ?? palette.textSecondary)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            Spacer(minLength: 0)
            if isBusy {
                ProgressView()
            } else if let status {
                Text(status)
                    .textStyle(.label)
                    .foregroundStyle(palette.accentText)
            }
        }
        .padding(.horizontal, Tokens.Spacing.md)
        .padding(.vertical, Tokens.Spacing.sm)
        .frame(minHeight: Tokens.Size.minInteractiveHeight + Tokens.Spacing.sm)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

struct SettingsDivider: View {
    @Environment(\.palette) private var palette

    var body: some View {
        Rectangle()
            .fill(palette.border)
            .frame(height: 1)
            .padding(.leading, Tokens.Spacing.md)
    }
}
