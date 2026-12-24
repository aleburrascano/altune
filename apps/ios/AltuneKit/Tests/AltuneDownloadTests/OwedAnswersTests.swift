import AltuneDownload
import Testing

@Suite("Which songs are owed an answer", .timeLimit(.minutes(1)))
struct OwedAnswersTests {
    private func running(_ ids: TrackID...) -> LifecycleState {
        LifecycleState(
            tracks: ids.map {
                let row = Row(names: .unknown, progress: .running(.finding, hasAudio: false))
                return LifecycleState.Track(id: $0, state: .row(row))
            })
    }

    private func askAll(_ owed: inout OwedAnswers, _ tracks: LifecycleState) -> [TrackID] {
        var asked: [TrackID] = []
        while let next = owed.next(in: tracks) { asked.append(next) }
        return asked
    }

    @Test("after a loss each running song is asked about once, in the order of the list")
    func eachOnce() {
        let tracks = running("a", "b")
        var owed = OwedAnswers()

        let isTaken = owed.eventsLost(in: tracks)
        let asked = askAll(&owed, tracks)

        #expect(isTaken)
        #expect(asked == ["a", "b"])
    }

    @Test("an answer counts, unless the song changed while it was asked")
    func outdated() {
        let tracks = running("a")
        var owed = OwedAnswers()
        _ = owed.eventsLost(in: tracks)
        _ = askAll(&owed, tracks)
        owed.trackChanged("a")

        let outdatedCounts = owed.answered("a")
        let askedAgain = askAll(&owed, tracks)
        let secondCounts = owed.answered("a")
        let askedAfter = askAll(&owed, tracks)

        #expect(!outdatedCounts)
        #expect(askedAgain == ["a"])
        #expect(secondCounts)
        #expect(askedAfter.isEmpty)
    }

    @Test("an error and a second loss wait for the round, and the round asks again")
    func waitsForRound() {
        let tracks = running("a")
        var owed = OwedAnswers()
        _ = owed.eventsLost(in: tracks)
        _ = askAll(&owed, tracks)
        owed.unsettled("a")

        let isTaken = owed.eventsLost(in: tracks)
        let askedBefore = askAll(&owed, tracks)
        let neededRound = owed.needsRound
        let wasLostAgain = owed.roundCame(in: tracks)
        let askedAfter = askAll(&owed, tracks)

        #expect(!isTaken)
        #expect(askedBefore.isEmpty)
        #expect(neededRound)
        #expect(wasLostAgain)
        #expect(askedAfter == ["a"])
    }

    @Test("a song that left the list is no longer asked about")
    func left() {
        var owed = OwedAnswers()
        _ = owed.eventsLost(in: running("a", "b"))

        let asked = askAll(&owed, running("b"))
        let askedOnReturn = askAll(&owed, running("a", "b"))

        #expect(asked == ["b"])
        #expect(askedOnReturn.isEmpty)
    }
}
