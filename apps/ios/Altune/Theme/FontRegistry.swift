import CoreText
import Foundation

enum FontRegistry {
    static let postScriptNames: [String: String] = [
        Tokens.FontFamily.displaySemiBold: "PlusJakartaSans-Bold",
        Tokens.FontFamily.displayMedium: "PlusJakartaSans-SemiBold",
        Tokens.FontFamily.bodyRegular: "Inter-Regular",
        Tokens.FontFamily.bodyMedium: "Inter-Medium",
        Tokens.FontFamily.bodySemiBold: "Inter-SemiBold",
    ]

    static func postScriptName(forFamily family: String) -> String {
        postScriptNames[family] ?? family
    }

    @discardableResult
    static func registerBundledFonts(in bundle: Bundle = .main) -> [URL] {
        let flat = bundle.urls(forResourcesWithExtension: "ttf", subdirectory: nil) ?? []
        let nested = bundle.urls(forResourcesWithExtension: "ttf", subdirectory: "Fonts") ?? []
        return (flat + nested).filter { url in
            CTFontManagerRegisterFontsForURL(url as CFURL, .process, nil)
        }
    }
}
