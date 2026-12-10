import AltuneDownload
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct RetryTests {
    @Test(
        "a documented problem code names its refusal",
        arguments: [
            ("download.retry_not_failed", RetryRefusal.notFailed),
            ("acquisition.job_in_flight", .alreadyRunning),
            ("acquisition.cooldown_active", .coolingDown),
            ("auth.throttled", .rateLimited),
            ("acquisition.paused", .paused),
            ("download.shutting_down", .paused),
            ("auth.unavailable", .unavailable),
        ])
    func byCode(code: String, refusal: RetryRefusal) {
        #expect(RetryRefusal(.answered(code: code, kind: .conflict)) == refusal)
    }

    @Test("a code it does not know falls back to the kind of the status")
    func byKind() {
        #expect(RetryRefusal(.answered(code: "brand.new", kind: .server)) == .server)
        #expect(RetryRefusal(.answered(code: nil, kind: .notFound)) == .notFound)
        #expect(RetryRefusal(.answered(code: nil, kind: .unauthorized)) == .signedOut)
        #expect(RetryRefusal(.answered(code: nil, kind: .rateLimited)) == .rateLimited)
        #expect(RetryRefusal(.answered(code: nil, kind: .rejected)) == .unknown)
    }

    @Test("a dropped connection is told apart from a slow server")
    func network() {
        #expect(RetryRefusal(.offline) == .offline)
        #expect(RetryRefusal(.noAnswer) == .timeout)
    }

    @Test("every refusal has words that say what to do and show no status number")
    func words() {
        for refusal in RetryRefusal.allCases {
            let message = refusal.message
            #expect(!message.isEmpty)
            #expect(message.range(of: #"\b\d{3}\b"#, options: .regularExpression) == nil)
        }
        #expect(
            RetryRefusal.timeout.message.contains("may or may not have started"))
    }
}
