public enum AudioSessionSignals {
    private static let interruptionBegan: UInt = 1
    private static let interruptionEnded: UInt = 0
    private static let shouldResumeOption: UInt = 1
    private static let oldDeviceUnavailable: UInt = 2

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

    public static func routeChange(reasonRaw: UInt?) -> RouteChange {
        reasonRaw == oldDeviceUnavailable ? .outputRemoved : .other
    }
}
