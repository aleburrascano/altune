import AltuneSearch
import AltuneTestCases
import Foundation
import Testing

private struct CaseFile: Decodable {
    let state: [StateRow]
    let asResult: [ResultRow]
}

private struct StateTrack: Decodable {
    let audioLinks: Int
    let openUrl: String?
    let geniusUrl: String?
    let ownedTrackId: String?
    let ownedStatus: String?
}

private struct StateRow: Decodable {
    let name: String
    let track: StateTrack
    let artistName: String?
    let expect: String
}

private struct ResultTrack: Decodable {
    let title: String
    let bestVersionTitle: String?
    let identityKey: String
    let coverUrl: String?
}

private struct ResultExpect: Decodable {
    let kind: String
    let title: String
    let subtitle: String?
    let album: String
    let identityKey: String
    let imageUrl: String?
    let confidence: String
}

private struct ResultRow: Decodable {
    let name: String
    let track: ResultTrack
    let artistName: String?
    let expect: ResultExpect
}

@Suite("An unreleased song's card follows the cases shared with the web", .timeLimit(.minutes(1)))
struct UnreleasedCardTests {
    private static func status(_ text: String?) throws -> OwnedStatus? {
        switch text {
        case nil: return nil
        case "pending": return .pending
        case "ready": return .ready
        case "failed": return .failed
        case "unknown": return .unknown
        default: throw TestCases.Failure.invalidPath("status \(text ?? "")")
        }
    }

    private static func confidence(_ text: String) throws -> Confidence {
        switch text {
        case "low": return .low
        case "medium": return .medium
        case "high": return .high
        default: throw TestCases.Failure.invalidPath("confidence \(text)")
        }
    }

    private static func state(_ text: String) throws -> UnreleasedCardState {
        let found: UnreleasedCardState? =
            [
                "play": .play, "add": .add, "saving": .saving, "failed": .failed,
                "unknown": .unknown, "open": .open, "genius": .genius, "disabled": .disabled,
            ][text]
        return try #require(found, "unknown card state \(text)")
    }

    @Test("every shared card state reads the same")
    func states() throws {
        let file = try TestCases.decode(CaseFile.self, at: "search/unreleased-card.json")
        #expect(!file.state.isEmpty)
        for row in file.state {
            let spec = row.track
            let ownership = try Self.status(spec.ownedStatus).flatMap { status in
                spec.ownedTrackId.map { Ownership(trackID: TrackID($0), status: status) }
            }
            let track = UnreleasedHit(
                identityKey: "u", title: "t",
                openURL: spec.openUrl.flatMap(URL.init(string:)),
                geniusURL: spec.geniusUrl.flatMap(URL.init(string:)),
                audioLinks: (0..<spec.audioLinks).map {
                    HitSource(provider: "youtube", externalID: "v\($0)")
                },
                ownership: ownership)

            let state = UnreleasedCard.state(for: track, artistName: row.artistName)

            #expect(state == (try Self.state(row.expect)), "\(row.name)")
            if state == .play {
                let hit = UnreleasedCard.asHit(track, artistName: row.artistName)
                #expect(hit.playableTrack != nil, "a Play button with nothing to play: \(row.name)")
            }
        }
    }

    @Test("a card never offers Play for a track the library cannot play")
    func playOnlyWhenPlayable() {
        let states: [OwnedStatus?] = [nil, .pending, .ready, .failed, .unknown]
        for status in states {
            for links in [0, 1] {
                for artist in [nil, "", "Ann"] {
                    let track = UnreleasedHit(
                        identityKey: "u", title: "t",
                        audioLinks: (0..<links).map {
                            HitSource(provider: "youtube", externalID: "v\($0)")
                        },
                        ownership: status.map { Ownership(trackID: "t1", status: $0) })

                    guard UnreleasedCard.state(for: track, artistName: artist) == .play else {
                        continue
                    }

                    let hit = UnreleasedCard.asHit(track, artistName: artist)
                    #expect(hit.playableTrack != nil, "\(String(describing: status)) \(links)")
                }
            }
        }
    }

    @Test("a saved unreleased song becomes the track the shared cases give")
    func results() throws {
        let file = try TestCases.decode(CaseFile.self, at: "search/unreleased-card.json")
        #expect(!file.asResult.isEmpty)
        for row in file.asResult {
            let track = UnreleasedHit(
                identityKey: IdentityKey(row.track.identityKey), title: row.track.title,
                coverURL: row.track.coverUrl.flatMap(URL.init(string:)),
                bestVersionTitle: row.track.bestVersionTitle)

            let hit = UnreleasedCard.asHit(track, artistName: row.artistName)

            #expect(row.expect.kind == "track", "\(row.name)")
            let expected = Hit(
                kind: .track, title: row.expect.title, subtitle: row.expect.subtitle,
                imageURL: row.expect.imageUrl.flatMap(URL.init(string:)),
                identityKey: IdentityKey(row.expect.identityKey), album: row.expect.album,
                confidence: try Self.confidence(row.expect.confidence))
            #expect(hit == expected, "\(row.name)")
        }
    }
}
