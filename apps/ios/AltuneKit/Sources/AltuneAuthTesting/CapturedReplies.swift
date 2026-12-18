import AltuneAuth
import Foundation
import HTTPTypes
import OpenAPIRuntime

public enum CapturedReplies {
    public enum Route: CaseIterable, Sendable {
        case password
        case refresh
        case googleCode
        case signUp
    }

    public static let emailUser = AuthUser(id: userID, email: "listener@altune.test")

    public static let user = emailUserJSON(
        createdAt: "2026-12-18T21:09:17.331335Z",
        updatedAt: "2026-12-18T21:09:17.393691Z",
        confirmedAt: "2026-12-18T21:09:17.338298Z",
        lastSignInAt: "2026-12-18T21:09:17.510032Z")

    public static let signUpDisabled = """
        {"code":422,"error_code":"signup_disabled","msg":"Signups not allowed for this instance"}
        """

    public static func reply(to route: Route) -> String {
        switch route {
        case .password: return password
        case .refresh: return token(user: user)
        case .googleCode: return googleCode
        case .signUp: return signUp
        }
    }

    public static func passwordReply(lastSignInAt: String) -> String {
        token(
            user: emailUserJSON(
                createdAt: "2026-12-18T21:09:17.331335Z",
                updatedAt: "2026-12-18T21:09:17.293336Z",
                confirmedAt: "2026-12-18T21:09:17.338298Z",
                lastSignInAt: lastSignInAt))
    }

    public static func server(status: Int = 200, json: String) -> OpenAPIAuthServer {
        OpenAPIAuthServer(
            serverURL: URL(fileURLWithPath: "/"),
            transport: CapturedTransport(status: status, json: json))
    }

    public static func session(
        by route: Route, from server: OpenAPIAuthServer
    ) async throws -> Session? {
        switch route {
        case .password:
            return try await server.signIn(email: "listener@altune.test", password: "pw")
        case .refresh:
            return try await server.refresh(refreshToken: "refresh-1")
        case .googleCode:
            return try await server.exchangeCode("code-1", verifier: "verifier-1")
        case .signUp:
            let outcome = try await server.signUp(
                email: "listener@altune.test", password: "pw", challenge: "c", redirectTo: "r")
            guard case .signedIn(let session) = outcome else { return nil }
            return session
        }
    }

    private static let userID = "11111111-1111-4111-8111-111111111111"
    private static let identityID = "22222222-2222-4222-8222-222222222222"

    private static let password = passwordReply(lastSignInAt: "2026-12-18T21:09:17.510032063Z")

    private static let signUp = token(
        user: emailUserJSON(
            createdAt: "2026-12-18T21:09:17.331335545Z",
            updatedAt: "2026-12-18T21:09:17.331335545Z",
            confirmedAt: "2026-12-18T21:09:17.338298724Z",
            lastSignInAt: "2026-12-18T21:09:17.351052827Z"))

    private static let googleCode = token(
        user: """
            {"id":"\(userID)","aud":"authenticated","role":"authenticated",
             "email":"listener@altune.test","email_confirmed_at":"2026-12-18T21:13:23.464673Z",
             "phone":"","confirmed_at":"2026-12-18T21:13:23.464673Z",
             "last_sign_in_at":"2026-12-18T21:13:23.464673838Z",
             "app_metadata":{"provider":"google","providers":["google"]},
             "user_metadata":\(googleProfile),
             "identities":[{"identity_id":"\(identityID)","id":"g-1","user_id":"\(userID)",
              "identity_data":\(googleProfile),"provider":"google",
              "last_sign_in_at":"2026-12-18T21:13:23.464673Z",
              "created_at":"2026-12-18T21:13:23.464673Z",
              "updated_at":"2026-12-18T21:13:23.464673Z","email":"listener@altune.test"}],
             "created_at":"2026-12-18T21:13:23.464673Z","updated_at":"2026-12-18T21:13:23.6032Z",
             "is_anonymous":false}
            """,
        extra: """
            ,"provider_token":"provider-access","provider_refresh_token":"provider-refresh"
            """)

    private static let googleProfile = """
        {"avatar_url":"https://altune.test/p.png","email":"listener@altune.test",
         "email_verified":true,"full_name":"A Listener","iss":"https://accounts.google.com",
         "name":"A Listener","picture":"https://altune.test/p.png","provider_id":"g-1","sub":"g-1"}
        """

    private static func token(user: String, extra: String = "") -> String {
        """
        {"access_token":"access-1","token_type":"bearer","expires_in":3600,
         "expires_at":1797631757,"refresh_token":"refresh-1","user":\(user)\(extra)}
        """
    }

    private static func emailUserJSON(
        createdAt: String, updatedAt: String, confirmedAt: String, lastSignInAt: String
    ) -> String {
        """
        {"id":"\(userID)","aud":"authenticated","role":"authenticated",
         "email":"listener@altune.test","email_confirmed_at":"\(confirmedAt)","phone":"",
         "confirmed_at":"\(confirmedAt)","last_sign_in_at":"\(lastSignInAt)",
         "app_metadata":{"provider":"email","providers":["email"]},
         "user_metadata":{"email_verified":true},
         "identities":[{"identity_id":"\(identityID)","id":"\(userID)","user_id":"\(userID)",
          "identity_data":{"email":"listener@altune.test","email_verified":true,
          "phone_verified":false,"sub":"\(userID)"},"provider":"email","last_sign_in_at":null,
          "created_at":"2026-12-18T21:09:17.331335Z","updated_at":"2026-12-18T21:09:17.293336Z",
          "email":"listener@altune.test"}],
         "created_at":"\(createdAt)","updated_at":"\(updatedAt)","is_anonymous":false}
        """
    }
}

private struct CapturedTransport: ClientTransport {
    let status: Int
    let json: String

    func send(
        _ request: HTTPRequest, body: HTTPBody?, baseURL: URL, operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var headers = HTTPFields()
        headers[.contentType] = "application/json"
        return (HTTPResponse(status: .init(code: status), headerFields: headers), HTTPBody(json))
    }
}
