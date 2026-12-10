import Observation

@MainActor
@Observable
final class FormSubmission {
    private(set) var state = AuthModel.Submission.idle

    var isSubmitting: Bool {
        state == .submitting
    }

    var failure: String? {
        if case .failed(let message) = state { return message }
        return nil
    }

    func run(_ work: () async -> FormResult) async {
        guard !isSubmitting else { return }
        state = .submitting
        switch await work() {
        case .done: state = .idle
        case .failed(let message): state = .failed(message: message)
        }
    }

    func clearFailure() {
        if failure != nil { state = .idle }
    }
}
