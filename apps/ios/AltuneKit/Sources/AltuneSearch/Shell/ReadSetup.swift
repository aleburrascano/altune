struct ReadSetup: Sendable {
    let counter: ReadCounter
    let signals: SearchSignals
}

struct SearchAccess: Sendable {
    let search: any SearchServer
    let setup: ReadSetup
}

struct DetailAccess: Sendable {
    let detail: any DetailServer
    let setup: ReadSetup
}
