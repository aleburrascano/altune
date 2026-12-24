package struct TextCutter {
    package static let longestPieceBytes = 65_536
    private static let longestCharacterBytes = 4

    private var held: [UInt8] = []

    package init() {}

    package mutating func read(_ byte: UInt8) -> String? {
        let full = isFull(before: byte) ? finish() : nil
        held.append(byte)
        return full ?? (byte == UInt8(ascii: "\n") ? finish() : nil)
    }

    package mutating func finish() -> String? {
        guard !held.isEmpty else { return nil }
        defer { held.removeAll(keepingCapacity: true) }
        return Self.text(held)
    }

    private func isFull(before byte: UInt8) -> Bool {
        let freeBytes = Self.longestPieceBytes - held.count
        return freeBytes == 0
            || (freeBytes < Self.longestCharacterBytes && !UTF8.isContinuation(byte))
    }

    private static func text(_ bytes: [UInt8]) -> String {
        var codec = UTF8()
        var rest = bytes.makeIterator()
        var scalars = String.UnicodeScalarView()
        while true {
            switch codec.decode(&rest) {
            case .scalarValue(let scalar): scalars.append(scalar)
            case .error: scalars.append("\u{FFFD}")
            case .emptyInput: return String(scalars)
            }
        }
    }
}
