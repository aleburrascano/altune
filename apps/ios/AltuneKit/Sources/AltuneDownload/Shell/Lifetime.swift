import AltuneShared

@MainActor
package final class Lifetime<Key: Hashable> {
    private enum State {
        case going([Key: @MainActor () -> Void])
        case ended
    }

    private let timers: any Timers
    private var state = State.going([:])

    package init(timers: any Timers) {
        self.timers = timers
    }

    package var isOver: Bool {
        switch state {
        case .going: false
        case .ended: true
        }
    }

    package func after(
        _ key: Key, milliseconds: Int, _ run: @escaping @MainActor () -> Void
    ) {
        stop(key)
        guard case .going(var cancels) = state else { return }
        cancels[key] = timers.after(milliseconds: milliseconds) { [weak self] in
            _ = self?.forget(key)
            run()
        }
        state = .going(cancels)
    }

    package func has(_ key: Key) -> Bool {
        guard case .going(let cancels) = state else { return false }
        return cancels[key] != nil
    }

    package func stop(_ key: Key) {
        forget(key)?()
    }

    package func end() {
        guard case .going(let cancels) = state else { return }
        state = .ended
        for cancel in cancels.values { cancel() }
    }

    private func forget(_ key: Key) -> (@MainActor () -> Void)? {
        guard case .going(var cancels) = state else { return nil }
        let cancel = cancels.removeValue(forKey: key)
        state = .going(cancels)
        return cancel
    }
}
