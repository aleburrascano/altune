private struct SiteKey: Hashable {
    let site: ObjectIdentifier
    let subject: AnyHashable?
}

private struct Rider: Hashable {
    let queue: ObjectIdentifier
    let member: ReadMember
}

@MainActor
private protocol ReadWaiters: AnyObject {
    func letRead(_ rider: Rider)
    func letGo(_ rider: Rider)
}

@MainActor
final class ReadSite<Answer: SkippedRead & Sendable> {
    fileprivate var riders: [Rider: CheckedContinuation<ReadTurn<Answer>, Never>] = [:]

    nonisolated init() {}

    fileprivate func answer(_ rider: Rider, _ answer: Answer) {
        riders.removeValue(forKey: rider)?.resume(returning: .answered(answer))
    }
}

extension ReadSite: ReadWaiters {
    fileprivate func letRead(_ rider: Rider) {
        riders.removeValue(forKey: rider)?.resume(returning: .reads)
    }

    fileprivate func letGo(_ rider: Rider) {
        riders.removeValue(forKey: rider)?.resume(returning: .left)
    }
}

@MainActor
final class ReadQueue {
    private var waitingLine = ReadLine<SiteKey>()
    private var waiting: [ReadMember: any ReadWaiters] = [:]
    private var watchLine = ReadWatches<SiteKey>()
    private var watchers: [ReadWatch: CheckedContinuation<Void, Never>] = [:]
    private let readCounter: ReadCounter

    nonisolated init(readCounter: ReadCounter) {
        self.readCounter = readCounter
    }

    @discardableResult
    func run<Answer>(
        at site: ReadSite<Answer>,
        about subject: AnyHashable? = nil,
        _ read: (ReadAsked) async -> Answer
    ) async -> Answer {
        let place = waitingLine.ask(at: SiteKey(site: ObjectIdentifier(site), subject: subject))
        wakeWatches()
        if case .waits(let member) = place, let ended = await turn(of: member, at: site).ended {
            return ended
        }
        let result = await readCounter.read(read)
        pass(cancelled: Task.isCancelled, answer: result, at: site)
        return result
    }

    private func turn<Answer>(
        of member: ReadMember, at site: ReadSite<Answer>
    ) async -> ReadTurn<Answer> {
        await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                site.riders[rider(member)] = continuation
                waiting[member] = site
                if Task.isCancelled { leave(member) }
            }
        } onCancel: {
            Task { @MainActor [weak self] in self?.leave(member) }
        }
    }

    private func leave(_ member: ReadMember) {
        waitingLine.leave(member)
        waiting.removeValue(forKey: member)?.letGo(rider(member))
    }

    private func pass<Answer>(cancelled: Bool, answer: Answer, at site: ReadSite<Answer>) {
        let handOff: ReadHandOff
        if cancelled {
            handOff = waitingLine.cancelRead()
        } else {
            handOff = waitingLine.endRead()
        }
        for member in handOff.ending {
            waiting[member] = nil
            site.answer(rider(member), answer)
        }
        guard let next = handOff.next else { return }
        waiting.removeValue(forKey: next)?.letRead(rider(next))
    }

    func waitUntil<Answer>(
        _ count: Int, waitAt site: ReadSite<Answer>, about subject: AnyHashable? = nil
    ) async {
        let key = SiteKey(site: ObjectIdentifier(site), subject: subject)
        let waiters = waitingLine.waiting(at: key)
        guard let watch = watchLine.watch(for: count, at: key, waiting: waiters) else { return }
        await withCheckedContinuation { watchers[watch] = $0 }
    }

    private func wakeWatches() {
        let line = waitingLine
        for watch in watchLine.met(line.waiting(at:)) {
            watchers.removeValue(forKey: watch)?.resume()
        }
    }

    private func rider(_ member: ReadMember) -> Rider {
        Rider(queue: ObjectIdentifier(self), member: member)
    }
}
