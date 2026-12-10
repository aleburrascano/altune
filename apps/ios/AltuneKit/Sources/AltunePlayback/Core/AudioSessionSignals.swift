/// What the audio session's notifications say, read from the raw numbers in their `userInfo`, so
/// the adapter only passes numbers on and the reading is tested here. The numbers are
/// `AVAudioSession.InterruptionType`, `InterruptionOptions` and `RouteChangeReason`.
public enum AudioSessionSignals {
    private static let interruptionBegan: UInt = 1
    private static let interruptionEnded: UInt = 0
    private static let shouldResumeOption: UInt = 1
    private static let oldDeviceUnavailable: UInt = 2

    /// Nil when the notification carries no kind of interruption this app knows.
    public static func interruption(typeRaw: UInt?, optionsRaw: UInt?) -> InterruptionEvent? {
        guard let typeRaw else { return nil }
        switch typeRaw {
        case interruptionBegan:
            return .began
        case interruptionEnded:
            let resumes = (optionsRaw ?? 0) & shouldResumeOption != 0
            return .ended(shouldResume: resumes)
        default:
            return nil
        }
    }

    /// Only the output going away (headphones pulled out) matters; every other change is `other`.
    public static func routeChange(reasonRaw: UInt?) -> RouteChange {
        reasonRaw == oldDeviceUnavailable ? .outputRemoved : .other
    }
}
