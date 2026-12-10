import AltuneSearch
import AltuneTelemetry

/// The `result_clicked` event for a tap on a search result.
public enum ResultClicks {
    /// `hits` is the whole list the person was looking at, in the order shown: the event says
    /// where in it the tapped result stood.
    public static func event(tapped hit: Hit, among hits: [Hit], searchID: String?) -> ClientEvent {
        DiscoveryEvents.resultClicked(
            searchID: searchID,
            tapped: TappedResult(
                result: ranked(hit), title: hit.title, subtitle: hit.subtitle,
                confidence: hit.confidence?.rawValue),
            rowPosition: 0,
            ranked: hits.map(ranked))
    }

    private static func ranked(_ hit: Hit) -> RankedResult {
        let source = hit.sources.first
        return RankedResult(
            kind: hit.kind.rawValue,
            provider: source?.provider,
            externalID: source?.externalID,
            resultSignature: hit.resultSignature)
    }
}
