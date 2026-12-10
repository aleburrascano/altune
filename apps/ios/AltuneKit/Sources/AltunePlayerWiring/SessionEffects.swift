/// Who is signed in, as far as the player and telemetry care.
public enum SessionStand: Equatable, Sendable {
    case signedIn(userID: String)
    case signedOut
    /// Restoring, or the session could not be read: nothing changes yet.
    case unknown
}

public enum SessionEffect: Equatable, Sendable {
    case setOwner(String?)
    /// Clears what telemetry holds and starts a new session.
    case signOutTelemetry
    case startPlayer
    case resetPlayer
}

/// What follows a change of who is signed in, in order: telemetry learns the owner and the
/// player brings the saved queue back; on sign-out telemetry is cleared and then has no owner
/// (as the web does), and the player forgets the queue so the next person never sees it.
public enum SessionEffects {
    public static func effects(
        from previous: SessionStand,
        to next: SessionStand
    ) -> [SessionEffect] {
        guard previous != next else { return [] }
        switch (previous, next) {
        case (.signedIn, .signedOut):
            return leaving
        case (.signedIn, .signedIn(let userID)):
            return leaving + entering(userID)
        case (_, .signedIn(let userID)):
            return entering(userID)
        default:
            return []
        }
    }

    private static let leaving: [SessionEffect] = [
        .signOutTelemetry, .setOwner(nil), .resetPlayer,
    ]

    private static func entering(_ userID: String) -> [SessionEffect] {
        [.setOwner(userID), .startPlayer]
    }
}
