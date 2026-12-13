import Foundation

public enum LibraryFormat {
    private static let secondsPerMinute = 60
    private static let bytesPerStep = 1000.0
    private static let sizeUnits = ["byte", "kB", "MB", "GB"]

    public static func duration(_ seconds: Double) -> String {
        let whole = seconds.isFinite ? Int(max(0, seconds.rounded(.down))) : 0
        let rest = whole % secondsPerMinute
        return "\(whole / secondsPerMinute):\(rest < 10 ? "0" : "")\(rest)"
    }

    public static func size(_ bytes: Int) -> String {
        var value = Double(max(0, bytes))
        var step = 0
        while value >= bytesPerStep && step < sizeUnits.count - 1 {
            value /= bytesPerStep
            step += 1
        }
        let unit = sizeUnits[step]
        guard step > 0 else { return "\(Int(value)) \(unit)" }
        let tenths = Int((value * 10).rounded())
        let fraction = tenths % 10 == 0 ? "" : ".\(tenths % 10)"
        return "\(tenths / 10)\(fraction) \(unit)"
    }

    public static func day(_ date: Date, in zone: TimeZone = .current) -> String {
        date.formatted(
            Date.FormatStyle(
                date: .abbreviated, time: .omitted, locale: Locale(identifier: "en_US"),
                timeZone: zone))
    }
}
