import AltuneSearch

enum ArtistWire {
    static let source = HitSource(provider: "youtube", externalID: "UC_daft")

    static func item(_ kind: String, _ id: String, title: String) -> String {
        """
        {"kind":"\(kind)","title":"\(title)","artists":["Daft Punk"],"explicit":false,\
        "sources":[{"provider":"youtube","external_id":"\(id)",\
        "url":"https://music.youtube.com/\(id)"}],\
        "identity_key":"identity-\(id)","favorite_key":"fav-\(id)"}
        """
    }

    static func section(_ kind: String, _ items: [String]) -> String {
        "{\"kind\":\"\(kind)\",\"items\":[\(items.joined(separator: ","))]}"
    }

    static func page(_ sections: [String], partial: [String] = []) -> String {
        let partial = partial.map { "\"\($0)\"" }.joined(separator: ",")
        return """
            {"artist":{"genres":["French house"]},\
            "sections":[\(sections.joined(separator: ","))],"partial":[\(partial)]}
            """
    }

    static let daftPunk = page([
        section("top_songs", [item("track", "lucky", title: "Get Lucky")]),
        section("albums", [item("album", "discovery", title: "Discovery")]),
        section("eps", [item("album", "alive", title: "Alive 1997")]),
        section("appears_on", [item("album", "tron", title: "TRON: Legacy")]),
    ])
}
