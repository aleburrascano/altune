import AltuneAPI

extension WireMapping {
    static func hitList(_ wire: Wire.ContentFetchResponseDTO) -> HitList {
        HitList(items: wire.items.map(hit), outcome: outcome(wire.status))
    }

    static func artistContent(_ wire: Wire.ArtistContentResponseDTO) -> ArtistContent {
        ArtistContent(topTracks: hitList(wire.topTracks), albums: hitList(wire.albums))
    }

    static func outcome(_ wire: Wire.ProviderStatusName) -> ProviderOutcome {
        switch wire {
        case .ok:
            return .answered
        case .pending:
            return .pending
        case .timeout, .error, .rateLimited, .circuitOpen:
            return .failed
        }
    }
}
