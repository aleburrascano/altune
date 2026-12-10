/// Volume is 0 to 1; anything else is limited to that, and not a number is silent.
public enum PlaybackVolume {
    public static let full = 1.0

    public static func clamped(_ value: Double) -> Double {
        value.isNaN ? 0 : min(1, max(0, value))
    }

    public static func label(_ volume: Double) -> String {
        "\(Int((volume * 100).rounded()))%"
    }
}
