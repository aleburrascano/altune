import Foundation

final class Answers<Answer: Sendable>: @unchecked Sendable {
    private let lock = NSLock()
    private var answers: [Answer]

    init(_ answers: [Answer]) {
        self.answers = answers
    }

    func next() -> Answer {
        lock.withLock { answers.count > 1 ? answers.removeFirst() : answers[0] }
    }
}
