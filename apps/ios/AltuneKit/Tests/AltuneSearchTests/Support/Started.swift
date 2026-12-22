import Testing

@MainActor
func started<Success: Sendable>(
    sourceLocation: SourceLocation = #_sourceLocation,
    _ work: @escaping @MainActor () async -> Success
) -> Task<Success, Never> {
    guard #available(macOS 26, iOS 26, *) else {
        Issue.record(
            "a call starts up to its first wait only with Task.immediate",
            sourceLocation: sourceLocation)
        return Task { await work() }
    }
    return Task.immediate { await work() }
}
