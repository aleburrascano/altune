import AltuneDownload
import Foundation
import Testing

@MainActor
final class ServiceRig {
    struct Ended: Equatable {
        let trackID: TrackID
        let end: EndReport
    }

    struct StateShown: Equatable {
        let source: StateSource
        let matches: Bool
    }

    let opener = FakeOpener()
    let clock = ManualScheduler()
    let acquisition = FakeAcquisition()
    let refreshes = Recorder<Bool>()
    let replaced = Recorder<TrackID>()
    let ends = Recorder<Ended>()
    let stillRunning = Recorder<TrackID>()
    let shown = Recorder<StateShown>()
    let warnings = Recorder<String>()
    let service: DownloadsService
    private var framesSent = 0

    init() {
        service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: opener, timers: clock, random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }),
                acquisition: acquisition,
                hooks: DownloadHooks(
                    onLibraryChanged: { [refreshes] in refreshes.add(true) },
                    onAudioReplaced: { [replaced] in replaced.add($0) },
                    reporting: DownloadReporting(
                        onStateChanged: { [shown] source in
                            { shown.add(StateShown(source: source, matches: $0)) }
                        },
                        onEnding: { [ends, stillRunning] trackID in
                            { news in
                                switch news {
                                case .ended(let end): ends.add(Ended(trackID: trackID, end: end))
                                case .stillRunning: stillRunning.add(trackID)
                                }
                            }
                        })),
                warn: { [warnings] in warnings.add($0) }))
    }

    func phase(_ trackID: TrackID = "t1") -> Phase? {
        row(trackID)?.phase
    }

    func row(_ trackID: TrackID = "t1") -> ShownDownload? {
        service.state.items.first { $0.trackID == trackID }
    }

    func connected() async {
        service.connect()
        await eventually { opener.streams.count == 1 }
    }

    func speaks(sourceLocation: SourceLocation = #_sourceLocation) async {
        let before = acquisition.listsAsked
        push(text: ": hi\n\n")
        await eventually("the list was not asked for", sourceLocation: sourceLocation) {
            acquisition.listsAsked == before + 1
        }
    }

    func listed(
        _ tracks: [ListedTrack]?,
        partOf: Int? = nil,
        sourceLocation: SourceLocation = #_sourceLocation
    ) async {
        await eventually("no list is asked for", sourceLocation: sourceLocation) {
            acquisition.openLists > 0
        }
        acquisition.answerOldestList(tracks, partOf: partOf)
        await tasksRan()
    }

    func comesBack(sourceLocation: SourceLocation = #_sourceLocation) async {
        let streams = opener.streams.count
        opener.end(streams - 1)
        await tasksRan()
        clock.advance(1_000)
        await eventually("the stream did not come back", sourceLocation: sourceLocation) {
            opener.streams.count == streams + 1
        }
        await speaks(sourceLocation: sourceLocation)
    }

    func push(_ event: String, _ trackID: TrackID = "t1", attempt: Int? = nil) {
        framesSent += 1
        let json = WireBody.payload(of: event, about: trackID.value, attempt: attempt)
        push(text: frameText(id: "\(framesSent)", event: event, json: json))
    }

    func push(text: String) {
        opener.push(text, to: opener.streams.count - 1)
    }

    func started(_ trackIDs: TrackID...) async {
        await connected()
        for trackID in trackIDs { push("track_acquisition_started", trackID) }
        await eventually { trackIDs.allSatisfy { phase($0) == .finding } }
    }

    func failed(_ trackID: TrackID = "t1") async {
        await connected()
        push("track_acquisition_failed", trackID)
        await eventually { phase(trackID) == .failed }
    }

    func asked(_ trackIDs: [TrackID], sourceLocation: SourceLocation = #_sourceLocation) async {
        await eventually("the server was not asked", sourceLocation: sourceLocation) {
            acquisition.asked.count >= trackIDs.count
        }
        await tasksRan()
        #expect(acquisition.asked == trackIDs, sourceLocation: sourceLocation)
    }

    func tasksRan() async {
        await AltuneDownloadTests.tasksRan()
    }
}
