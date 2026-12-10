import AltunePlayerWiring
import Testing

private actor Order {
    private(set) var seen: [String] = []

    func add(_ step: String) {
        seen.append(step)
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SerialWorkTests {
    @Test("a slow step finishes before the next one starts")
    func inOrder() async {
        let order = Order()
        let work = SerialWork()

        work.enqueue {
            for _ in 0..<200 { await Task.yield() }
            await order.add("sign-out")
        }
        work.enqueue { await order.add("owner") }
        await work.idle()

        #expect(await order.seen == ["sign-out", "owner"])
    }

    @Test("idle returns at once when nothing was handed over")
    func nothingToWaitFor() async {
        await SerialWork().idle()
    }
}
