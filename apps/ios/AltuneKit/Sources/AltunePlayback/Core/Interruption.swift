/// What the player does when another app takes the audio, or the output goes away. Another app
/// pausing the music resumes it afterwards only if it was playing, and only if the person did
/// not choose pause or play in between.
struct InterruptionPolicy: Equatable {
    enum Action: Equatable {
        case none
        case pause
        case resume
    }

    private var resumeAfter = false

    mutating func interruption(_ event: InterruptionEvent, isPlaying: Bool) -> Action {
        switch event {
        case .began:
            resumeAfter = isPlaying
            return isPlaying ? .pause : .none
        case .ended(let shouldResume):
            defer { resumeAfter = false }
            return resumeAfter && shouldResume ? .resume : .none
        }
    }

    /// Headphones pulled out stops the music; it does not start again by itself.
    mutating func routeChange(_ change: RouteChange, isPlaying: Bool) -> Action {
        guard change == .outputRemoved else { return .none }
        resumeAfter = false
        return isPlaying ? .pause : .none
    }

    /// The person pressed play or pause: an interruption that ends later must not undo it.
    mutating func personChose() {
        resumeAfter = false
    }
}
