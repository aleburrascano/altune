import AltuneSearch
import Testing

@Suite(
    "A version row shows the version's label, or its title when it has none",
    .timeLimit(.minutes(1)))
struct VersionRowValueTests {
    @Test("a version with a label shows the label, one without shows its title")
    func text() {
        let labelled = VersionRowValue(
            index: 0, version: UnreleasedVersion(title: "Demo", label: "Early", quality: "CDQ"))
        let plain = VersionRowValue(index: 1, version: UnreleasedVersion(title: "Demo"))

        #expect(labelled.text == "Early")
        #expect(labelled.quality == "CDQ")
        #expect(plain.text == "Demo")
        #expect(labelled.id != plain.id)
    }
}
