public enum PinnedNames {
    static let unfinishedSuffix = ".tmp"
    static let defaultExtension = "mp3"
    static let maxIDLength = 128
    static let maxExtensionLength = 8

    public static func isSafeID(_ value: String) -> Bool {
        guard (1...maxIDLength).contains(value.utf8.count) else { return false }
        return value.utf8.allSatisfy(isNameByte)
    }

    public static func fileName(trackID: String, url: String) -> String? {
        guard isSafeID(trackID) else { return nil }
        return "\(trackID).\(fileExtension(of: url))"
    }

    public static func unfinishedName(_ name: String) -> String {
        name + unfinishedSuffix
    }

    public static func isUnfinished(_ name: String) -> Bool {
        name.hasSuffix(unfinishedSuffix)
    }

    public static func trackID(ofFile name: String) -> String? {
        let parts = name.split(separator: ".", omittingEmptySubsequences: false)
        guard parts.count == 2, !parts[1].isEmpty else { return nil }
        let id = String(parts[0])
        return isSafeID(id) ? id : nil
    }

    public static func withoutSignedQuery(_ url: String) -> String {
        String(url.prefix { $0 != "?" })
    }

    private static func fileExtension(of url: String) -> String {
        let segments = withoutSignedQuery(url)
            .split(separator: "/", omittingEmptySubsequences: false)
        guard let last = segments.last, let dot = last.lastIndex(of: ".") else {
            return defaultExtension
        }
        let candidate = last[last.index(after: dot)...]
        let plain =
            (1...maxExtensionLength).contains(candidate.utf8.count)
            && candidate.utf8.allSatisfy(isAlphanumeric)
            && ".\(candidate)" != unfinishedSuffix
        return plain ? String(candidate) : defaultExtension
    }

    private static func isAlphanumeric(_ byte: UInt8) -> Bool {
        (0x30...0x39).contains(byte) || (0x41...0x5A).contains(byte)
            || (0x61...0x7A).contains(byte)
    }

    private static func isNameByte(_ byte: UInt8) -> Bool {
        isAlphanumeric(byte) || byte == 0x5F || byte == 0x2D
    }
}
