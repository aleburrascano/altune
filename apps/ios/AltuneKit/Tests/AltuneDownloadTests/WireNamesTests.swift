import AltuneAPI
import AltuneDownload
import Testing

@Suite("The app knows every word the server's contract names", .timeLimit(.minutes(1)))
struct WireNamesTests {
    private typealias Schema = Components.Schemas

    private static let events: [String] = [
        Schema.ResyncFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionStartedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionProgressFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionCompletedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAcquisitionFailedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackReplaceFailedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackDeletedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAddedToLibraryFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackAddedToPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TracksAddedToPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TrackRemovedFromPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.TracksRemovedFromPlaylistFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistCreatedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistDeletedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistRenamedFrame.EventPayload.allCases.map(\.rawValue),
        Schema.PlaylistReorderedFrame.EventPayload.allCases.map(\.rawValue),
    ].flatMap(\.self)

    @Test("every event of the stream means something", arguments: events)
    func event(name: String) {
        #expect(Signal(ServerFrame(id: "1", event: name, data: [:])) != .unknown)
    }

    @Test("every stage of a download shows as a step", arguments: Schema.AcquisitionStage.allCases)
    func stage(_ stage: Components.Schemas.AcquisitionStage) {
        #expect(InFlightPhase(stage: stage.rawValue) != nil)
    }
}
