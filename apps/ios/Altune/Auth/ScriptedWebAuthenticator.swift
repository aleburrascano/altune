#if DEBUG
    import Foundation

    @MainActor
    final class ScriptedWebAuthenticator: WebAuthenticator {
        enum Script {
            case returns(URL)
            case cancelled
            case fails
        }

        private(set) var requests: [URL] = []
        var script: Script

        init(_ script: Script = .cancelled) {
            self.script = script
        }

        func authenticate(url: URL, callbackScheme: String) async throws -> URL? {
            requests.append(url)
            switch script {
            case .returns(let callback): return callback
            case .cancelled: return nil
            case .fails: throw WebAuthenticationFailure.couldNotStart
            }
        }
    }
#endif
