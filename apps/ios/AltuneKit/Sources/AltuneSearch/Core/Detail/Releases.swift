import AltuneStrings

public enum ReleaseGroup: Equatable, Sendable, CaseIterable {
    case albums
    case singles
    case compilations

    public var title: String {
        switch self {
        case .albums:
            return Strings.Library.Chip.Albums.title
        case .singles:
            return Strings.Search.Artist.Singles.title
        case .compilations:
            return Strings.Search.Artist.Compilations.title
        }
    }

    init(_ recordType: RecordType) {
        switch recordType {
        case .album, .unknown:
            self = .albums
        case .single, .extendedPlay:
            self = .singles
        case .compilation:
            self = .compilations
        }
    }
}

public struct ReleaseSection: Equatable, Sendable, Identifiable {
    public let group: ReleaseGroup
    public let view: ListView

    public var id: ReleaseGroup { group }

    package init(group: ReleaseGroup, view: ListView) {
        self.group = group
        self.view = view
    }
}

extension ListView {
    package var releaseSections: [ReleaseSection] {
        guard case .items(let hits) = self else {
            return [ReleaseSection(group: .albums, view: self)]
        }
        return ReleaseGroup.allCases.compactMap { group in
            let items = hits.filter { ReleaseGroup($0.recordType) == group }
            return items.isEmpty ? nil : ReleaseSection(group: group, view: .items(items))
        }
    }
}
