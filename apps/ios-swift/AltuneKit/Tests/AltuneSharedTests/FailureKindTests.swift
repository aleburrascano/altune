import AltuneShared
import Testing

struct FailureKindTests {
    @Test(
        "an HTTP status maps to the kind the Expo client gives it",
        arguments: [
            (401, FailureKind.unauthorized),
            (403, .unauthorized),
            (404, .notFound),
            (410, .notFound),
            (408, .timeout),
            (429, .rateLimited),
            (409, .conflict),
            (500, .server),
            (503, .server),
            (599, .server),
            (400, .rejected),
            (422, .rejected),
            (200, .unknown),
            (302, .unknown),
            (0, .unknown),
        ]
    )
    func statusMapsToKind(status: Int, expected: FailureKind) {
        #expect(FailureKind(status: status) == expected)
    }
}
