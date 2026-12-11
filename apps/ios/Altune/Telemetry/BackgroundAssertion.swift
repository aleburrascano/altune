import UIKit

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
