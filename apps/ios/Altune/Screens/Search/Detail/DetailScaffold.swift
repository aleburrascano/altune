import AltuneIcons
import AltunePlayerWiring
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct DetailHeader<Controls: View>: View {
    private static var artworkSize: CGFloat { 200 }

    let title: String
    let line: String?
    var note: String?
    let imageURL: URL?
    var isRound = false
    @ViewBuilder let controls: Controls

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.md) {
            Artwork(url: imageURL, size: Self.artworkSize, isRound: isRound)
                .shadow(
                    color: Tokens.Shadow.Cover.color,
                    radius: Tokens.Shadow.Cover.blur / 2,
                    x: Tokens.Shadow.Cover.offsetX,
                    y: Tokens.Shadow.Cover.offsetY
                )
                .padding(.bottom, Tokens.Spacing.sm)
            Text(title)
                .textStyle(.displayL)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.isHeader)
            if let line {
                Text(line)
                    .textStyle(.body)
                    .foregroundStyle(palette.textSecondary)
                    .multilineTextAlignment(.center)
            }
            if let note {
                Text(note)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .multilineTextAlignment(.center)
            }
            controls
        }
        .frame(maxWidth: .infinity)
    }
}

struct DetailGate<Content: View>: View {
    let resolution: HitResolution
    let kind: EventDetailShownKind
    let retryAction: ActionName
    let onRetry: @MainActor () -> Void
    let content: (Hit) -> Content

    @Environment(\.searchEvents) private var searchEvents

    init(
        resolution: HitResolution,
        kind: EventDetailShownKind,
        retryAction: ActionName,
        onRetry: @escaping @MainActor () -> Void,
        @ViewBuilder content: @escaping (Hit) -> Content
    ) {
        self.resolution = resolution
        self.kind = kind
        self.retryAction = retryAction
        self.onRetry = onRetry
        self.content = content
    }

    var body: some View {
        switch resolution.phase {
        case .loading:
            LoadingRow(label: Strings.Library.Loading.status)
        case .failed(let message):
            ErrorNotice(message: message, onRetry: onRetry, retryAction: retryAction)
        case .missing:
            EmptyStateView(
                icon: Icon.notFound,
                title: Strings.Search.Detail.Missing.title,
                message: Strings.Search.Detail.NotInResults.failed
            )
        case .ready(let hit):
            content(hit)
                .environment(\.detailHit, hit)
                .onAppear { searchEvents?.detailShown(hit: hit, kind: kind) }
                .onDisappear { searchEvents?.detailLeft(hit: hit) }
        }
    }
}

struct HitListSection: View {
    let title: String
    let view: ListView
    let emptyText: String
    let actions: RowActions
    var savesDisabled = false
    let retryAction: ActionName
    var settles: EventDetailSettledContentKind?
    let onRetry: @MainActor () -> Void

    @Environment(\.detailHit) private var detailHit
    @Environment(\.searchEvents) private var searchEvents

    private func settle(_ current: ListView) {
        guard let kind = settles, let hit = detailHit,
            let settlement = DetailSettlement(kind: kind, list: current)
        else { return }
        searchEvents?.detailSettled(hit: hit, settlement)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            SectionTitle(title)
            switch view {
            case .loading:
                LoadingRow(label: Strings.Library.Loading.status)
            case .error(let message):
                ErrorNotice(message: message, onRetry: onRetry, retryAction: retryAction)
            case .pending:
                VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                    MutedText(Strings.Search.List.Pending.status)
                    ActionButton(
                        Strings.Search.CheckAgain.action, action: retryAction, perform: onRetry
                    )
                    .buttonStyle(PillButtonStyle(kind: .secondary))
                }
            case .failed:
                ErrorNotice(
                    message: Strings.Search.List.Source.failed,
                    onRetry: onRetry,
                    retryAction: retryAction
                )
            case .empty:
                MutedText(emptyText)
            case .items(let hits):
                HitRows(hits: hits, actions: actions, savesDisabled: savesDisabled)
            }
        }
        .onChange(of: view, initial: true) { _, current in settle(current) }
    }
}

struct DetailPage<Content: View>: View {
    @ViewBuilder let content: Content

    @Environment(\.palette) private var palette

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xl) {
                content
            }
            .padding(.horizontal, Tokens.Spacing.lg)
            .padding(.vertical, Tokens.Spacing.md)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .background(palette.canvas)
        .toolbar(.visible, for: .navigationBar)
        .toolbarBackground(palette.canvas, for: .navigationBar)
        .navigationBarTitleDisplayMode(.inline)
    }
}
