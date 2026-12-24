public struct VersionRowValue: Equatable, Sendable, Identifiable {
    public let id: RowID
    public let text: String
    public let quality: String?

    package init(index: Int, version: UnreleasedVersion) {
        id = RowID("\(index):\(version.title)")
        text = version.label ?? version.title
        quality = version.quality
    }
}
