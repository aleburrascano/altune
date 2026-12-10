import AltuneLibrary
import SwiftUI

/// The search box, the four tabs and the sort of the Library screen.
struct LibraryControls: View {
    let model: LibraryModel
    @Binding var text: String

    @Environment(\.palette) private var palette

    private var isTooShort: Bool {
        let typed = text.trimmingCharacters(in: .whitespacesAndNewlines)
        return !typed.isEmpty && typed.count < LibraryText.minimumQueryLength
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            if model.isSearchable {
                SearchBox(
                    prompt: "Search your library",
                    text: $text,
                    onSubmit: { model.setQuery(text) },
                    onClear: { text = "" }
                )
                if isTooShort {
                    MutedText(
                        "Type at least \(LibraryText.minimumQueryLength) characters to search.")
                }
            }
            chips
            sortMenu
        }
    }

    private var chips: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: Tokens.Spacing.sm) {
                ForEach(LibraryChip.allCases, id: \.self) { chip in
                    Button(chip.label) { model.select(chip) }
                        .buttonStyle(ChipButtonStyle(isSelected: chip == model.chip))
                        .accessibilityAddTraits(chip == model.chip ? .isSelected : [])
                        .accessibilityIdentifier("library-chip-\(chip.label)")
                }
            }
        }
        .scrollClipDisabled()
    }

    private var sortMenu: some View {
        Menu {
            Picker(
                "Sort by",
                selection: Binding(get: { model.sort }, set: { model.setSort($0) })
            ) {
                ForEach(model.sortOptions, id: \.self) { option in
                    Text(option.label).tag(option)
                }
            }
        } label: {
            Label("Sort: \(model.sort.label)", systemImage: "arrow.up.arrow.down")
                .textStyle(.label)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
        }
        .accessibilityIdentifier("library-sort")
    }
}
