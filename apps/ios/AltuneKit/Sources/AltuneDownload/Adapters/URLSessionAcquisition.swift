import AltuneShared
import Foundation

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

public struct URLSessionAcquisition: AcquisitionPort {
    private struct Problem: Decodable {
        let code: String?
    }

    private let baseURL: URL
    private let tokens: any AccessTokenSource
    private let session: URLSession

    public init(baseURL: URL, tokens: any AccessTokenSource, session: URLSession = .shared) {
        self.baseURL = baseURL
        self.tokens = tokens
        self.session = session
    }

    public func retry(trackID: String) async -> RetryOutcome {
        guard let request = await request(trackID: trackID) else { return .refused(.unknown) }
        do {
            let (body, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else { return .refused(.unknown) }
            if (200..<300).contains(http.statusCode) { return .started }
            let code = (try? JSONDecoder().decode(Problem.self, from: body))?.code
            return .refused(
                RetryRefusal(.answered(code: code, kind: FailureKind(status: http.statusCode))))
        } catch let error as URLError {
            return .refused(RetryRefusal(error.code == .timedOut ? .noAnswer : .offline))
        } catch {
            return .refused(.unknown)
        }
    }

    private func request(trackID: String) async -> URLRequest? {
        var segment = CharacterSet.urlPathAllowed
        segment.remove(charactersIn: "/")
        guard let encoded = trackID.addingPercentEncoding(withAllowedCharacters: segment),
            var components = URLComponents(url: baseURL, resolvingAgainstBaseURL: false)
        else { return nil }
        var base = components.percentEncodedPath
        if base.hasSuffix("/") { base.removeLast() }
        components.percentEncodedPath = base + "/v1/tracks/\(encoded)/retry"
        guard let url = components.url else { return nil }
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue(
            CorrelationScope.idForRequest(), forHTTPHeaderField: CorrelationScope.headerName)
        if let token = await tokens.accessToken() {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        return request
    }
}
