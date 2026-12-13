import AltuneLibrary
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct TrackDetailsSheet: View {
    @State private var model: TrackDetailsModel

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette

    init(model: TrackDetailsModel) {
        _model = State(initialValue: model)
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                    Text(model.title)
                        .textStyle(.bodyStrong)
                        .foregroundStyle(palette.textPrimary)
                    rows(model.rows)
                    facts
                }
                .padding(Tokens.Spacing.lg)
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .background(palette.canvas)
            .navigationTitle(Strings.Library.Track.Details.title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    ActionButton(
                        Strings.Library.Track.Details.Close.action,
                        action: .libraryBrowseTrackDetailsClose
                    ) {
                        dismiss()
                    }
                }
            }
            .task { await model.load() }
        }
        .presentationDetents([.medium, .large])
    }

    @ViewBuilder private var facts: some View {
        switch model.facts {
        case .loading:
            LoadingRow(label: Strings.Library.Track.Details.Loading.status)
        case .none:
            MutedText(Strings.Library.Track.Details.None.empty)
        case .loaded(let found):
            rows(found)
        case .failed(let message):
            ErrorNotice(
                message: message,
                onRetry: { Task { await model.load() } },
                retryAction: .libraryBrowseTrackDetailsRetry
            )
        }
    }

    private func rows(_ rows: [DetailRow]) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            ForEach(rows) { row in
                VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                    Text(row.label)
                        .textStyle(.caption)
                        .foregroundStyle(palette.textSecondary)
                    Text(row.value)
                        .textStyle(.body)
                        .foregroundStyle(palette.textPrimary)
                        .fixedSize(horizontal: false, vertical: true)
                }
                .accessibilityElement(children: .combine)
            }
        }
    }
}
