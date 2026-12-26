import AltuneShared
import AltuneStrings

extension Hit {
    public var facts: [FactValue] {
        var facts: [FactValue] = []
        if let album {
            facts.append(FactValue(label: Strings.Search.Fact.Album.title, value: album))
        }
        if let year {
            facts.append(FactValue(label: Strings.Search.Fact.Year.title, value: String(year)))
        }
        if let durationSeconds {
            facts.append(
                FactValue(
                    label: Strings.Search.Fact.Length.title,
                    value: DurationText.minutesAndSeconds(durationSeconds)))
        }
        if let genre {
            facts.append(FactValue(label: Strings.Search.Fact.Genre.title, value: genre))
        }
        if !featuredArtists.isEmpty {
            facts.append(
                FactValue(
                    label: Strings.Library.Featuring.title,
                    value: NameList.joining(featuredArtists),
                    links: featuredArtists))
        }
        return facts
    }
}
