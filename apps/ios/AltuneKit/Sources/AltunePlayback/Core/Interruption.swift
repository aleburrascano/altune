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

    mutating func routeChange(_ change: RouteChange, isPlaying: Bool) -> Action {
        guard change == .outputRemoved else { return .none }
        resumeAfter = false
        return isPlaying ? .pause : .none
    }

    mutating func personChose() {
        resumeAfter = false
    }
}
