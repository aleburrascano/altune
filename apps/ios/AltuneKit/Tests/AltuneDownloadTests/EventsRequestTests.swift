import AltuneDownload
import AltuneShared
import Foundation
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

@Suite("What the app asks the event stream for", .timeLimit(.minutes(1)))
struct EventsRequestTests {
    private let server = URL(fileURLWithPath: "/api/")

    @Test("it asks as the signed-in person, from the last event, under the request's own id")
    func headers() async {
        let request = await CorrelationScope.run("corr-1") {
            StreamRequest(lastEventID: "evt-9").urlRequest(to: server, token: "tok")
        }

        #expect(request.url?.path == "/api/v1/events")
        #expect(request.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
        #expect(request.value(forHTTPHeaderField: "Accept") == "text/event-stream")
        #expect(request.value(forHTTPHeaderField: "Last-Event-ID") == "evt-9")
        #expect(request.value(forHTTPHeaderField: "X-Correlation-ID") == "corr-1")
    }

    @Test("the first request names no last event")
    func firstRequest() {
        let request = StreamRequest(lastEventID: "").urlRequest(to: server, token: "tok")

        #expect(request.value(forHTTPHeaderField: "Last-Event-ID") == nil)
    }
}
