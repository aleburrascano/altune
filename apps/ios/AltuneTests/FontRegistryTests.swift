import Testing
import UIKit

@testable import Altune

struct FontRegistryTests {
    @Test("every font family the design tokens name renders from a bundled font file")
    func tokenFamiliesRender() {
        FontRegistry.registerBundledFonts()

        for family in FontRegistry.postScriptNames.keys {
            let name = FontRegistry.postScriptName(forFamily: family)
            #expect(UIFont(name: name, size: 16) != nil, "\(family) -> \(name) is unavailable")
        }
    }

    @Test("the map covers exactly the families of the tokens")
    func mapCoversTokens() {
        let tokenFamilies: Set = [
            Tokens.FontFamily.displaySemiBold,
            Tokens.FontFamily.displayMedium,
            Tokens.FontFamily.bodyRegular,
            Tokens.FontFamily.bodyMedium,
            Tokens.FontFamily.bodySemiBold,
        ]

        #expect(Set(FontRegistry.postScriptNames.keys) == tokenFamilies)
    }
}
