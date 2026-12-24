import AltuneDownload
import AltuneDownloadTesting
import Foundation
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

@Suite("The fake and the real server port answer alike", .timeLimit(.minutes(1)))
struct AcquisitionContractTests {
    enum Port: CaseIterable {
        case fake
        case real

        func accepting() -> any AcquisitionPort {
            switch self {
            case .fake: ScriptedAcquisition(outcome: .started)
            case .real: OpenAPIAcquisition.over(.text(202, ""))
            }
        }

        func coolingDown() -> any AcquisitionPort {
            switch self {
            case .fake: ScriptedAcquisition(outcome: .refused(.coolingDown))
            case .real:
                OpenAPIAcquisition.over(
                    .wire(429, WireBody.problem(status: 429, code: .acquisition_cooldownActive)))
            }
        }

        func running() -> any AcquisitionPort {
            switch self {
            case .fake: ScriptedAcquisition(outcome: .started)
            case .real: OpenAPIAcquisition.over(.wire(200, WireBody.status(.pending)))
            }
        }

        func listing() -> any AcquisitionPort {
            let names = TrackNames(title: "First Light", artist: "Ada Artist")
            let track = ListedTrack(id: "t1", phase: .downloading, names: names)
            return switch self {
            case .fake: ScriptedAcquisition(outcome: .started, list: [track])
            case .real: OpenAPIAcquisition.over(.wire(200, WireBody.running([("t1", .download)])))
            }
        }

        func withoutTheTrack() -> any AcquisitionPort {
            switch self {
            case .fake: ScriptedAcquisition(outcome: .refused(.notFound), report: .missing)
            case .real: OpenAPIAcquisition.over(.text(404, ""))
            }
        }

        func offline() -> any AcquisitionPort {
            switch self {
            case .fake:
                ScriptedAcquisition(outcome: .refused(.offline), report: .unknown, list: nil)
            case .real: OpenAPIAcquisition.over(.failure(URLError(.notConnectedToInternet)))
            }
        }
    }

    @Test("a retry is started or refused with the server's reason", arguments: Port.allCases)
    func retry(port: Port) async {
        #expect(await port.accepting().retry(trackID: "t1") == .started)
        #expect(await port.coolingDown().retry(trackID: "t1") == .refused(.coolingDown))
    }

    @Test("a song that still downloads is pending", arguments: Port.allCases)
    func running(port: Port) async {
        #expect(await port.running().status(trackID: "t1") == .pending)
    }

    @Test("a song the server does not know is missing", arguments: Port.allCases)
    func missing(port: Port) async {
        #expect(await port.withoutTheTrack().retry(trackID: "t1") == .refused(.notFound))
        #expect(await port.withoutTheTrack().status(trackID: "t1") == .missing)
    }

    @Test("the songs that run are listed with their step and names", arguments: Port.allCases)
    func listing(port: Port) async {
        let tracks = await port.listing().running()?.tracks
        #expect(tracks?.map(\.id) == ["t1"])
        #expect(tracks?.map(\.phase) == [.downloading])
        #expect(tracks?.map(\.names.title) == ["First Light"])
    }

    @Test("with no connection a retry is offline and a status is unknown", arguments: Port.allCases)
    func offline(port: Port) async {
        #expect(await port.offline().running() == nil)
        #expect(await port.offline().retry(trackID: "t1") == .refused(.offline))
        #expect(await port.offline().status(trackID: "t1") == .unknown)
    }
}
