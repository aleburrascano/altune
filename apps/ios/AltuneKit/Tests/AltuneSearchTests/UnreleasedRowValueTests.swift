import AltuneSearch
import Foundation
import Testing

@Suite("An unreleased row says what is known about the song", .timeLimit(.minutes(1)))
struct UnreleasedRowValueTests {
    @Test("an unreleased row says what is known and links only to a web address")
    func unreleasedRow() {
        let row = UnreleasedRowValue(
            UnreleasedHit(identityKey: "k", title: "Leak") {
                $0.artistName = "Daft Punk"
                $0.releaseDate = "2027-01-01"
                $0.quality = "Lossless"
                $0.versions = [
                    UnreleasedVersion(title: "Leak"),
                    UnreleasedVersion(title: "Leak (snippet)", label: "Snippet", quality: "Low"),
                    UnreleasedVersion(title: "Leak (demo)"),
                ]
                $0.openURL = URL(string: "https://example.test/leak")
                $0.openHost = "example.test"
                $0.offStreaming = true
            })

        #expect(row.details == "Daft Punk · 2027-01-01 · Lossless · Not on streaming services")
        #expect(row.openLabel == "Open Leak on example.test")
        #expect(row.versionsText == "3 versions")
        #expect(row.versionsLabel == "Show 3 versions of Leak")
        #expect(row.versions.map(\.text) == ["Leak", "Snippet", "Leak (demo)"])
        #expect(row.versions.map(\.quality) == [nil, "Low", nil])
        #expect(Set(row.versions.map(\.id)).count == 3)
    }

    @Test("an unreleased track with one version offers no versions list")
    func unreleasedRowWithOneVersion() {
        let row = UnreleasedRowValue(
            UnreleasedHit(identityKey: "k", title: "Leak") {
                $0.versions = [UnreleasedVersion(title: "A")]
            }
        )

        #expect(row.versions.isEmpty)
        #expect(row.versionsText == nil)
        #expect(row.versionsLabel == nil)
        #expect(row.details == "Release date not known")
    }

    @Test("an unreleased row shows its failure, and saving while it is saved")
    func shownFailureAndSaving() {
        let plain = UnreleasedRowValue(UnreleasedHit(identityKey: IdentityKey("u"), title: "Leak"))

        let failed = plain.shown(failure: "Couldn't save.", isSaving: false)
        let saving = plain.shown(failure: nil, isSaving: true)

        #expect(failed.error == "Couldn't save.")
        #expect(failed.card == .disabled)
        #expect(saving.card == .saving)
        #expect(saving.error == nil)
    }
}
