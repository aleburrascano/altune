import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct AllResultsView: View {
    let model: ResultsModel
    let actions: RowActions

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.xl) {
            if let page = model.firstPage {
                if let top = page.topResult {
                    VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                        SectionLabel(Strings.Search.Results.Top.title)
                        ResultRowView(row: actions.row(for: top, at: 0), actions: actions)
                    }
                }
                if page.sections.isEmpty && page.topResult == nil {
                    HitRows(hits: page.results, actions: actions)
                }
                ForEach(Array(page.sections.enumerated()), id: \.offset) { _, section in
                    SectionBlock(section: section, actions: actions, onSeeAll: { model.select($0) })
                }
            }
            UnreleasedResultsView(model: model, actions: actions, isPreview: true)
        }
    }
}

private struct SectionBlock: View {
    let section: HitSection
    let actions: RowActions
    let onSeeAll: (ResultsFilter) -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle(section.kind.pluralTitle)
                Spacer()
                if let filter = section.seeAllFilter {
                    ActionButton(Strings.Search.SeeAll.action, action: .discoverSeeAllOpen) {
                        onSeeAll(filter)
                    }
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.accentText)
                    .frame(minHeight: Tokens.Size.touchTarget)
                    .accessibilityLabel(
                        section.kind.seeAllLabel ?? Strings.Search.SeeAll.action
                    )
                    .accessibilityIdentifier("see-all-\(section.kind.rawValue)")
                }
            }
            HitRows(
                hits: Array(section.items.prefix(ResultsFilter.sectionPreviewCount)),
                actions: actions
            )
        }
    }
}

struct HitRows: View {
    let hits: [Hit]
    let actions: RowActions
    var savesDisabled = false

    var body: some View {
        LazyVStack(alignment: .leading, spacing: 0) {
            ForEach(hits.enumerated().map { actions.row(for: $1, at: $0) }) { row in
                ResultRowView(row: row, actions: actions, savesDisabled: savesDisabled)
            }
        }
    }
}
