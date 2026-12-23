import AltuneShared
import AltuneStrings

package enum SaveGuard {
    package static func state(of hit: Hit, isSaving: Bool) -> SaveState {
        isSaving ? .saving : hit.saveState
    }

    package static func readFailureText(
        _ failure: RequestFailure?, isRowUnread: Bool, hasMessage: Bool
    ) -> String? {
        guard let failure, isRowUnread, !hasMessage else { return nil }
        return FailureMessage.text(failure, Strings.Search.Save.Refresh.failed(reason:))
    }

    package static func guardsAdded(_ added: Bool, showsList: Bool) -> Bool {
        added && showsList
    }

    package static func guarded(_ added: [Hit], showsList: Bool) -> [SaveKey] {
        guard guardsAdded(true, showsList: showsList) else { return [] }
        return added.map(\.saveKey)
    }

    package static func showsBusy(_ hit: Hit) -> Bool {
        !hit.isRetry
    }

    package static func isSaving(_ hit: Hit, isBusy: Bool, isUnread: Bool) -> Bool {
        isBusy || (isUnread && hit.saveState == .add)
    }

    package static func isSaving(_ hit: Hit, busy: Set<SaveKey>, unread: Set<SaveKey>) -> Bool {
        isSaving(hit, isBusy: busy.contains(hit.saveKey), isUnread: unread.contains(hit.saveKey))
    }

    package static func canSave(_ hit: Hit, isSaving: Bool) -> Bool {
        hit.saveState.isActionable && !isSaving
    }
}
