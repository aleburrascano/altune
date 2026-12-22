import AltuneShared
import Observation

@MainActor
@Observable
final class FormSubmission {
    private(set) var state = ActionState<String>.idle

    var isSubmitting: Bool {
        state.isRunning
    }

    var failure: String? {
        state.failure
    }

    func run(_ work: () async -> FormResult) async {
        guard !isSubmitting else { return }
        state = .running
        switch await work() {
        case .done: state = .idle
        case .failed(let message): state = .failed(message)
        }
    }

    func clearFailure() {
        if failure != nil { state = .idle }
    }
}
