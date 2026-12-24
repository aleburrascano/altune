import AltuneAPI
import AltuneShared

extension AsyncSequence where Self: Sendable, Element == UInt8 {
    package func textChunks() -> AsyncThrowingStream<String, any Error> {
        nonisolated(unsafe) var bytes = makeAsyncIterator()
        nonisolated(unsafe) var cutter = TextCutter()
        return AsyncThrowingStream {
            do {
                while let byte = try await bytes.next() {
                    if let piece = cutter.read(byte) { return piece }
                }
                return cutter.finish()
            } catch {
                throw RequestFailure(from: error)
            }
        }
    }
}
