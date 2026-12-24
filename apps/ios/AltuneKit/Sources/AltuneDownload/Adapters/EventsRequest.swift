import AltuneShared
import Foundation

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

extension StreamRequest {
    package func urlRequest(to serverURL: URL, token: String) -> URLRequest {
        var request = URLRequest(url: serverURL.appendingPathComponent("v1/events"))
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        request.setValue("text/event-stream", forHTTPHeaderField: "Accept")
        request.setValue(
            CorrelationScope.idForRequest(), forHTTPHeaderField: CorrelationScope.headerName)
        if lastEventID != .none {
            request.setValue(lastEventID.value, forHTTPHeaderField: "Last-Event-ID")
        }
        return request
    }
}
