package enum DetailPolling {
    package static func keepsPolling(hit: Hit?, rows: [Hit]?) -> Bool {
        (hit.map { [$0] } ?? []).anyAcquiring || (rows ?? []).anyAcquiring
    }
}
