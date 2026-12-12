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

    public func status(trackID: String) async -> StatusOutcome {
        guard let request = await request(trackID: trackID, suffix: "status", method: "GET") else {
            return .unavailable(.unknown)
        }
        do {
            let (body, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else { return .unavailable(.unknown) }
            guard (200..<300).contains(http.statusCode) else {
                let code = (try? JSONDecoder().decode(Problem.self, from: body))?.code
                return .unavailable(
                    RetryRefusal(.answered(code: code, kind: FailureKind(status: http.statusCode))))
            }
            guard let wire = try? JSONDecoder().decode(StatusWire.self, from: body),
                let status = TrackStatus(rawValue: wire.acquisitionStatus)
            else { return .unavailable(.unknown) }
            return .reported(
                ServerStatus(
                    trackID: trackID, status: status, failureReason: wire.failureReason,
                    stages: wire.serverFacts?.stages))
        } catch let error as URLError {
            return .unavailable(RetryRefusal(error.code == .timedOut ? .noAnswer : .offline))
        } catch {
            return .unavailable(.unknown)
        }
    }

    private struct StatusWire: Decodable {
        let acquisitionStatus: String
        let failureReason: String?
        let serverFacts: Facts?

        enum CodingKeys: String, CodingKey {
            case acquisitionStatus = "acquisition_status"
            case failureReason = "failure_reason"
            case serverFacts = "server_facts"
        }
    }

    private struct Facts: Decodable {
        let queueWaitMs: Int?
        let searchMs: Int?
        let selectMs: Int?
        let downloadMs: Int?
        let verifyMs: Int?
        let tagMs: Int?
        let storeMs: Int?
        let updateTrackMs: Int?

        enum CodingKeys: String, CodingKey {
            case queueWaitMs = "queue_wait_ms"
            case searchMs = "search_ms"
            case selectMs = "select_ms"
            case downloadMs = "download_ms"
            case verifyMs = "verify_ms"
            case tagMs = "tag_ms"
            case storeMs = "store_ms"
            case updateTrackMs = "update_track_ms"
        }

        var stages: AcquisitionStages {
            AcquisitionStages(
                queueWaitMs: queueWaitMs, searchMs: searchMs, selectMs: selectMs,
                downloadMs: downloadMs, verifyMs: verifyMs, tagMs: tagMs, storeMs: storeMs,
                updateTrackMs: updateTrackMs)
        }
    }

    private func request(
        trackID: String,
        suffix: String = "retry",
        method: String = "POST"
    ) async -> URLRequest? {
        var segment = CharacterSet.urlPathAllowed
        segment.remove(charactersIn: "/")
        guard let encoded = trackID.addingPercentEncoding(withAllowedCharacters: segment),
            var components = URLComponents(url: baseURL, resolvingAgainstBaseURL: false)
        else { return nil }
        var base = components.percentEncodedPath
        if base.hasSuffix("/") { base.removeLast() }
        components.percentEncodedPath = base + "/v1/tracks/\(encoded)/\(suffix)"
        guard let url = components.url else { return nil }
        var request = URLRequest(url: url)
        request.httpMethod = method
        request.setValue(
            CorrelationScope.idForRequest(), forHTTPHeaderField: CorrelationScope.headerName)
        if let token = await tokens.accessToken() {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        return request
    }
}
