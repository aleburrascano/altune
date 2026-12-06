import AltuneNetworking
import Testing

struct AuthTransportTests {
    @Test("a sign-in request gives up after the ten seconds the Expo client allows")
    func requestsTimeOutAfterTenSeconds() {
        let configuration = AuthTransport.makeSession().configuration

        #expect(configuration.timeoutIntervalForRequest == 10)
        #expect(configuration.timeoutIntervalForResource == 10)
    }
}
