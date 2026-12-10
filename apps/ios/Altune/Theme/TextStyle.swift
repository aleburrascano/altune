import SwiftUI

struct TextStyle {
    let fontFamily: String
    let fontSize: CGFloat
    let letterSpacing: CGFloat
    let relativeTo: Font.TextStyle

    static let displayL = TextStyle(
        fontFamily: Tokens.TextStyle.DisplayL.fontFamily,
        fontSize: Tokens.TextStyle.DisplayL.fontSize,
        letterSpacing: Tokens.TextStyle.DisplayL.letterSpacing,
        relativeTo: .title
    )
    static let title = TextStyle(
        fontFamily: Tokens.TextStyle.Title.fontFamily,
        fontSize: Tokens.TextStyle.Title.fontSize,
        letterSpacing: 0,
        relativeTo: .title3
    )
    static let body = TextStyle(
        fontFamily: Tokens.TextStyle.Body.fontFamily,
        fontSize: Tokens.TextStyle.Body.fontSize,
        letterSpacing: 0,
        relativeTo: .body
    )
    static let bodyStrong = TextStyle(
        fontFamily: Tokens.TextStyle.BodyStrong.fontFamily,
        fontSize: Tokens.TextStyle.BodyStrong.fontSize,
        letterSpacing: 0,
        relativeTo: .body
    )
    static let label = TextStyle(
        fontFamily: Tokens.TextStyle.Label.fontFamily,
        fontSize: Tokens.TextStyle.Label.fontSize,
        letterSpacing: 0,
        relativeTo: .subheadline
    )
    static let caption = TextStyle(
        fontFamily: Tokens.TextStyle.Caption.fontFamily,
        fontSize: Tokens.TextStyle.Caption.fontSize,
        letterSpacing: 0,
        relativeTo: .caption
    )
    static let overline = TextStyle(
        fontFamily: Tokens.TextStyle.Overline.fontFamily,
        fontSize: Tokens.TextStyle.Overline.fontSize,
        letterSpacing: Tokens.TextStyle.Overline.letterSpacing,
        relativeTo: .caption2
    )
}

extension View {
    func textStyle(_ style: TextStyle) -> some View {
        let name = FontRegistry.postScriptName(forFamily: style.fontFamily)
        return font(.custom(name, size: style.fontSize, relativeTo: style.relativeTo))
            .tracking(style.letterSpacing)
    }
}
