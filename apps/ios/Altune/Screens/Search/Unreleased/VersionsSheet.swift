import AltuneSearch
import AltuneStrings
import SwiftUI

struct VersionsSheet: View {
    let row: UnreleasedRowValue

    @Environment(\.palette) private var palette
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                    ForEach(row.versions) { version in
                        VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                            Text(version.text)
                                .textStyle(.bodyStrong)
                                .foregroundStyle(palette.textPrimary)
                            if let quality = version.quality {
                                Text(quality)
                                    .textStyle(.label)
                                    .foregroundStyle(palette.textSecondary)
                            }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .accessibilityElement(children: .combine)
                    }
                }
                .padding(Tokens.Spacing.lg)
            }
            .background(palette.canvas)
            .navigationTitle(row.title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button(Strings.Search.Versions.Close.action) { dismiss() }
                        .accessibilityIdentifier("versions-close")
                }
            }
        }
        .presentationDetents([.medium, .large])
        .presentationBackground(palette.canvas)
        .themed()
    }
}
