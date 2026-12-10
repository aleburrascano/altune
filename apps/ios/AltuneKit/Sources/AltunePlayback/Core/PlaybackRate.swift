/// The playback speeds every client offers (`extras/sleep-timer.json` lists them).
public enum PlaybackRate {
    public static let normal = 1.0
    public static let options: [Double] = [0.75, 1, 1.25, 1.5, 1.75, 2]

    public static func isOffered(_ value: Double) -> Bool {
        options.contains(value)
    }

    /// `1.5×`, and `1×` for a whole number.
    public static func label(_ rate: Double) -> String {
        let text = rate == rate.rounded() ? String(Int(rate)) : String(rate)
        return "\(text)×"
    }
}
