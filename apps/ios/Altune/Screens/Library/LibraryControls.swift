import AltuneIcons
import AltuneLibrary
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct LibraryControls: View {
    let model: LibraryModel
    @Binding var text: String

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry

    private var isTooShort: Bool {
        let typed = text.trimmingCharacters(in: .whitespacesAndNewlines)
        return !typed.isEmpty && typed.count < LibraryText.minimumQueryLength
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            if model.isSearchable {
                SearchBox(
                    prompt: Strings.Library.Search.placeholder,
                    text: $text,
                    onSubmit: {
                        telemetry.perform(.libraryBrowseQuerySubmit)
                        model.setQuery(text)
                    },
                    onClear: { text = "" },
                    clearAction: .libraryBrowseQueryClear
                )
                if isTooShort {
                    MutedText(
                        Strings.Library.Search.Short.body(count: LibraryText.minimumQueryLength))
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
                    ActionButton(chip.label, action: .libraryBrowseFilterSelect) {
                        model.select(chip)
                    }
                    .buttonStyle(ChipButtonStyle(isSelected: chip == model.chip))
                    .accessibilityAddTraits(chip == model.chip ? .isSelected : [])
                    .accessibilityIdentifier("library-chip-\(chip.rawValue)")
                }
            }
        }
        .scrollClipDisabled()
    }

    private var sortMenu: some View {
        Menu {
            Picker(
                Strings.Library.Sort.Field.title,
                selection: Binding(get: { model.sort }, set: { model.setSort($0) })
            ) {
                ForEach(model.sortOptions, id: \.self) { option in
                    Text(option.label).tag(option)
                }
            }
        } label: {
            Label(
                Strings.Library.Sort.Current.title(sort: model.sort.label),
                systemImage: Icon.sort.systemName
            )
            .textStyle(.label)
            .foregroundStyle(palette.accentText)
            .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
        }
        .accessibilityIdentifier("library-sort")
    }
}
