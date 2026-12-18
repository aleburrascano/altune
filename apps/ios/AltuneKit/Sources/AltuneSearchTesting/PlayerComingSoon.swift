import AltuneSearch
import AltuneStrings

public struct PlayerComingSoon: PlaybackPort {
    public static let notice = Strings.Playback.Player.ComingSoon.status

    public init() {}

    public func play(_ request: PlayRequest) -> PlayOutcome {
        PlayOutcome(started: false, notice: Self.notice)
    }
}
