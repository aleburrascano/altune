import AltuneAuth
import AltunePlayback
import AltunePlayerWiring

/// Carries out what a change of who is signed in means for the player and telemetry. The rules
/// are `SessionEffects`; this only runs them.
@MainActor
final class SessionCoordinator {
    private let player: PlayerController
    private let telemetry: AppTelemetry
    private var stand = SessionStand.unknown

    init(player: PlayerController, telemetry: AppTelemetry) {
        self.player = player
        self.telemetry = telemetry
    }

    static func stand(for phase: AuthModel.Phase) -> SessionStand {
        switch phase {
        case .signedIn(let user): .signedIn(userID: user.id)
        case .signedOut: .signedOut
        case .restoring, .unavailable: .unknown
        }
    }

    func phaseChanged(to phase: AuthModel.Phase) {
        let next = Self.stand(for: phase)
        let effects = SessionEffects.effects(from: stand, to: next)
        stand = next
        telemetry.apply(effects)
        for effect in effects {
            switch effect {
            case .startPlayer: player.start()
            case .resetPlayer: player.reset()
            case .setOwner, .signOutTelemetry: break
            }
        }
    }

    /// The scene left the front: the queue position is saved and telemetry is sent.
    func sceneEnteredBackground() {
        let player = player
        telemetry.flushBeforeSuspending { await player.flushAndWait() }
    }

    func sceneBecameActive() {
        telemetry.flush()
    }
}
