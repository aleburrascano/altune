public struct VersionRowValue: Equatable, Sendable, Identifiable {
    public let id: String
    public let text: String
    public let quality: String?

    package init(index: Int, version: UnreleasedVersion) {
        id = "\(index):\(version.title)"
        text = version.label ?? version.title
        quality = version.quality
    }
}
