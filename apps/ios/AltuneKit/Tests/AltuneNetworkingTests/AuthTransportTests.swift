import AltuneNetworking
import Testing

struct AuthTransportTests {
    @Test("a sign-in request gives up after the ten seconds the Expo client allows")
    func requestsTimeOutAfterTenSeconds() {
        let configuration = AuthTransport.makeSession().configuration

        #expect(configuration.timeoutIntervalForRequest == 10)
        #expect(configuration.timeoutIntervalForResource == 10)
    }

    @Test("a telemetry send gives up after five seconds, so a flush at the background ends in time")
    func telemetryTimesOutAfterFiveSeconds() {
        let configuration = AuthTransport.makeSession(
            timeoutSeconds: AuthTransport.telemetryTimeoutSeconds
        ).configuration

        #expect(configuration.timeoutIntervalForRequest == 5)
        #expect(configuration.timeoutIntervalForResource == 5)
    }
}
