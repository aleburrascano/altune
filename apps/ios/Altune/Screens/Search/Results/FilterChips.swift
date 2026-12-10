import AltuneSearch
import SwiftUI

struct FilterChips: View {
    let filters: [ResultsFilter]
    let selected: ResultsFilter
    let onSelect: (ResultsFilter) -> Void

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: Tokens.Spacing.sm) {
                ForEach(filters, id: \.self) { filter in
                    Button(filter.title) { onSelect(filter) }
                        .buttonStyle(ChipButtonStyle(isSelected: filter == selected))
                        .accessibilityAddTraits(filter == selected ? .isSelected : [])
                        .accessibilityIdentifier("filter-\(filter.title)")
                }
            }
        }
        .scrollClipDisabled()
    }
}
