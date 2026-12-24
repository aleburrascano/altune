import AltuneStrings

public enum SaveState: Equatable, Sendable {
    case add
    case saving
    case ready
    case failed
    case unknown

    package var text: String {
        switch self {
        case .add:
            return Strings.Search.Save.Add.action
        case .saving:
            return Strings.Search.Save.Saving.status
        case .ready:
            return Strings.Search.Save.Saved.status
        case .failed:
            return Strings.Search.Save.Retry.action
        case .unknown:
            return Strings.Library.Track.Ready.status
        }
    }

    func label(for title: String) -> String {
        switch self {
        case .add:
            return Strings.Search.Save.Add.label(title: title)
        case .saving:
            return Strings.Search.Save.Saving.label(title: title)
        case .ready, .unknown:
            return Strings.Search.Save.Saved.label(title: title)
        case .failed:
            return Strings.Search.Save.Retry.label(title: title)
        }
    }

    package var isActionable: Bool {
        switch self {
        case .add, .failed:
            return true
        case .saving, .ready, .unknown:
            return false
        }
    }

    package var explanation: String {
        switch self {
        case .add:
            return Strings.Search.Ownership.Add.status
        case .saving:
            return Strings.Search.Ownership.Saving.status
        case .ready, .unknown:
            return Strings.Search.Ownership.Ready.status
        case .failed:
            return Strings.Search.Ownership.Download.failed
        }
    }
}
