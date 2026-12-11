public enum SessionStand: Equatable, Sendable {
    case signedIn(userID: String)
    case signedOut
    case unknown
}

public enum SessionEffect: Equatable, Sendable {
    case setOwner(String?)
    case signOutTelemetry
    case startPlayer
    case resetPlayer
}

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
