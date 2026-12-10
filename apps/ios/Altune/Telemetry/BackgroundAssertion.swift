import UIKit

/// Asks iOS for time to finish work after the app leaves the front. `begin` takes the
/// assertion; `end` gives it back, and does nothing when it is already given back. When iOS
/// says the time is up, `onExpire` runs and the assertion ends.
@MainActor
final class BackgroundAssertion {
    private let name: String
    private var identifier = UIBackgroundTaskIdentifier.invalid

    init(name: String) {
        self.name = name
    }

    func begin(onExpire: @escaping @MainActor () -> Void) {
        identifier = UIApplication.shared.beginBackgroundTask(withName: name) { [weak self] in
            onExpire()
            self?.end()
        }
    }

    func end() {
        guard identifier != .invalid else { return }
        UIApplication.shared.endBackgroundTask(identifier)
        identifier = .invalid
    }
}
