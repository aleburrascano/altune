import AltuneDownload
import AltuneShared

@MainActor
final class FakeOpener: StreamOpener {
    enum Step {
        case live
        case refused(status: Int, retryAfter: String?)
        case fails(RequestFailure)
        case answersLate
    }

    private var steps: [Step]
    private var late: [CheckedContinuation<Void, Never>] = []
    private(set) var requests: [StreamRequest] = []
    private(set) var streams: [AsyncThrowingStream<String, any Error>.Continuation] = []

    init(_ steps: Step...) {
        self.steps = steps
    }

    func open(_ request: StreamRequest) async throws(RequestFailure) -> StreamOpening {
        requests.append(request)
        let step = steps.isEmpty ? Step.live : steps.removeFirst()
        switch step {
        case .refused(let status, let retryAfter):
            return .refused(status: status, retryAfter: retryAfter)
        case .fails(let failure):
            throw failure
        case .answersLate:
            await withCheckedContinuation { late.append($0) }
            return openStream()
        case .live:
            return openStream()
        }
    }

    private func openStream() -> StreamOpening {
        let (stream, continuation) = AsyncThrowingStream<String, any Error>.makeStream()
        streams.append(continuation)
        return .open(chunks: stream)
    }

    func answerLate() {
        late.removeFirst().resume()
    }

    func push(_ text: String, to index: Int = 0) {
        streams[index].yield(text)
    }

    func end(_ index: Int = 0) {
        streams[index].finish()
    }
}

func frameText(id: String, event: String, json: String) -> String {
    "id: \(id)\nevent: \(event)\ndata: \(json)\n\n"
}
