import AuthenticationServices
import Foundation
import UIKit

enum WebAuthenticationFailure: Error, Equatable {
    case couldNotStart
}

@MainActor
protocol WebAuthenticator {
    func authenticate(url: URL, callbackScheme: String) async throws -> URL?
}

@MainActor
final class SystemWebAuthenticator: WebAuthenticator {
    private let anchors = AnchorProvider()
    private var active: ASWebAuthenticationSession?

    func authenticate(url: URL, callbackScheme: String) async throws -> URL? {
        defer { active = nil }
        return try await withCheckedThrowingContinuation { continuation in
            let session = ASWebAuthenticationSession(
                url: url,
                callbackURLScheme: callbackScheme
            ) { callback, error in
                if let callback {
                    continuation.resume(returning: callback)
                } else if (error as? ASWebAuthenticationSessionError)?.code == .canceledLogin {
                    continuation.resume(returning: nil)
                } else {
                    continuation.resume(throwing: error ?? WebAuthenticationFailure.couldNotStart)
                }
            }
            session.presentationContextProvider = anchors
            active = session
            if !session.start() {
                active = nil
                continuation.resume(throwing: WebAuthenticationFailure.couldNotStart)
            }
        }
    }
}

private final class AnchorProvider: NSObject, ASWebAuthenticationPresentationContextProviding {
    nonisolated func presentationAnchor(
        for session: ASWebAuthenticationSession
    ) -> ASPresentationAnchor {
        MainActor.assumeIsolated {
            let windows = UIApplication.shared.connectedScenes
                .compactMap { $0 as? UIWindowScene }
                .flatMap(\.windows)
            return windows.first(where: \.isKeyWindow) ?? ASPresentationAnchor()
        }
    }
}
