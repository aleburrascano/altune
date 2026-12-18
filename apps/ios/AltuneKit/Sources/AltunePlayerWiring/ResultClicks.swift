import AltuneSearch
import AltuneTelemetry

public enum ResultClicks {
    public static func event(
        tapped hit: Hit, among hits: [Hit], searchID: SearchID?
    ) -> ClientEvent {
        DiscoveryEvents.resultClicked(
            searchID: searchID?.value,
            tapped: TappedResult(result: ranked(hit), confidence: hit.confidence?.rawValue),
            rowPosition: 0,
            ranked: hits.map(ranked))
    }

    private static func ranked(_ hit: Hit) -> RankedResult {
        let source = hit.sources.first
        return RankedResult(
            kind: hit.kind.rawValue,
            provider: source?.provider,
            externalID: source?.externalID.value,
            resultSignature: hit.resultSignature?.value)
    }
}
