public enum PlaybackRate {
    public static let normal = 1.0
    public static let options: [Double] = [0.75, 1, 1.25, 1.5, 1.75, 2]

    public static func isOffered(_ value: Double) -> Bool {
        options.contains(value)
    }

    public static func label(_ rate: Double) -> String {
        let text = rate == rate.rounded() ? String(Int(rate)) : String(rate)
        return "\(text)×"
    }
}
