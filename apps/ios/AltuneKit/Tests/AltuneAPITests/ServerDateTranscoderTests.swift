import AltuneAPI
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct ServerDateTranscoderTests {
    private let transcoder = ServerDateTranscoder()

    @Test(
        "a date is read with any number of digits of a second, to the millisecond",
        arguments: [
            ("2026-12-18T07:46:40Z", 1_797_580_000),
            ("2026-12-18T07:46:40.12Z", 1_797_580_000.12),
            ("2026-12-18T07:46:40.123456Z", 1_797_580_000.123),
            ("2026-12-18T07:46:40.123456789Z", 1_797_580_000.123),
            ("2026-12-18T09:46:40.5+02:00", 1_797_580_000.5),
            ("2026-12-18T09:46:40+02:00", 1_797_580_000),
        ])
    func reads(text: String, seconds: TimeInterval) throws {
        let date = try transcoder.decode(text)

        #expect(abs(date.timeIntervalSince1970 - seconds) < 0.001)
    }

    @Test(
        "text that is not a full date is refused",
        arguments: ["", "2026-12-18", "2026-12-18T07:46:40.Z", "yesterday"])
    func refuses(text: String) {
        #expect(throws: (any Error).self) { try transcoder.decode(text) }
    }

    @Test("a date is sent in whole seconds")
    func sends() throws {
        let sent = try transcoder.encode(Date(timeIntervalSince1970: 1_797_580_000))

        #expect(sent == "2026-12-18T07:46:40Z")
    }
}
