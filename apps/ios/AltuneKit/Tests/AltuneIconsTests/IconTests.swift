import AltuneIcons
import Foundation
import Testing

struct IconTests {
    private static let source = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
        .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
        .appendingPathComponent("packages/icons/icons.json")

    private func glyphs() throws -> [String: String] {
        let data = try Data(contentsOf: Self.source)
        let root = try #require(
            try JSONSerialization.jsonObject(with: data) as? [String: [String: String]])
        return root.compactMapValues { $0["ios"] }
    }

    @Test("every icon in icons.json is a case with the SF Symbol the file names")
    func casesFollowTheSource() throws {
        let expected = try glyphs()
        #expect(!expected.isEmpty)
        for (name, symbol) in expected {
            let icon = try #require(Icon(rawValue: name), "icons.json names \(name)")
            #expect(icon.systemName == symbol)
        }
    }

    @Test("the enum has no case that icons.json lacks")
    func noExtraCases() throws {
        #expect(Set(Icon.allCases.map(\.rawValue)) == Set(try glyphs().keys))
    }

    @Test("no two icons share an SF Symbol")
    func symbolsAreUnique() {
        let symbols = Icon.allCases.map(\.systemName)
        #expect(Set(symbols).count == symbols.count)
    }
}
