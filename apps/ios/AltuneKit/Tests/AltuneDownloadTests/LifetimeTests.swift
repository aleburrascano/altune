import AltuneDownload
import Testing

@MainActor
@Suite("A lifetime ends the timers of its owner", .timeLimit(.minutes(1)))
struct LifetimeTests {
    private enum Key {
        case first
        case second
    }

    private let clock = ManualScheduler()
    private let life: Lifetime<Key>
    private let ran = Recorder<String>()

    init() {
        life = Lifetime(timers: clock)
    }

    private func start(_ key: Key, writing text: String) {
        life.after(key, milliseconds: 1_000) { [ran] in ran.add(text) }
    }

    @Test("a second timer under one key takes the place of the first")
    func replaces() {
        start(.first, writing: "old")
        start(.first, writing: "new")

        clock.advance(1_000)

        #expect(ran.values == ["new"])
    }

    @Test("a stopped timer does not run, and the others go on")
    func stops() {
        start(.first, writing: "first")
        start(.second, writing: "second")

        life.stop(.first)
        clock.advance(1_000)

        #expect(ran.values == ["second"])
    }

    @Test("a timer waits from its start until it runs, and can start itself again")
    func waits() {
        #expect(!life.has(.first))
        life.after(.first, milliseconds: 1_000) { [life, ran] in
            ran.add("waits: \(life.has(.first))")
            life.after(.first, milliseconds: 1_000) { ran.add("again") }
        }
        #expect(life.has(.first))

        clock.advance(1_000)
        #expect(life.has(.first))
        clock.advance(1_000)

        #expect(ran.values == ["waits: false", "again"])
        #expect(!life.has(.first))
    }

    @Test("an ended lifetime runs nothing, leaves no timer behind and starts none")
    func ends() {
        start(.first, writing: "first")
        start(.second, writing: "second")

        life.end()
        #expect(clock.pending == 0)
        start(.first, writing: "late")
        clock.advance(1_000)

        #expect(ran.values.isEmpty)
        #expect(!life.has(.first))
    }
}
