public enum SavedFailure: Equatable, Sendable {
    case fileMissing
    case sizeMismatch
}

public struct SavedVerification: Equatable, Sendable {
    public let checked: Int
    public let missing: Int
    public let sizeMismatched: Int
    public let fileCheckMs: Int

    public init(checked: Int, missing: Int, sizeMismatched: Int, fileCheckMs: Int) {
        self.checked = checked
        self.missing = missing
        self.sizeMismatched = sizeMismatched
        self.fileCheckMs = fileCheckMs
    }

    public var intact: Bool {
        missing == 0 && sizeMismatched == 0
    }

    public var firstFailure: SavedFailure? {
        if missing > 0 { return .fileMissing }
        if sizeMismatched > 0 { return .sizeMismatch }
        return nil
    }

    public var errorPct: Double {
        guard checked > 0 else { return 0 }
        return Double(missing + sizeMismatched) * 100 / Double(checked)
    }

    static func of(
        entries: [PinnedEntry],
        onDisk: [String: StoredFile],
        fileCheckMs: Int
    ) -> SavedVerification {
        let ready = entries.filter { $0.status == .ready }
        var missing = 0
        var mismatched = 0
        for entry in ready {
            guard let file = onDisk[entry.trackID] else {
                missing += 1
                continue
            }
            if entry.bytes > 0, file.size != entry.bytes { mismatched += 1 }
        }
        return SavedVerification(
            checked: ready.count, missing: missing, sizeMismatched: mismatched,
            fileCheckMs: fileCheckMs)
    }
}
