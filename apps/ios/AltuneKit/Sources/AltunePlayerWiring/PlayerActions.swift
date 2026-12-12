import AltunePlayback
import AltuneTelemetry

extension PlayerControl {
    public var catalogAction: ActionName {
        switch self {
        case .pause, .play, .replay: .playerUiTransportToggle
        case .retry: .playerUiPlaybackRetry
        case .skip: .playerUiTransportNext
        }
    }
}

extension QueueMenu.Action {
    public var catalogAction: ActionName {
        switch self {
        case .moveToTop, .moveUp: .queueItemEarlier
        case .moveDown: .queueItemLater
        case .remove: .queueItemRemove
        }
    }
}
