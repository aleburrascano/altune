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

        func offline() -> any AcquisitionPort {
            switch self {
            case .fake:
                ScriptedAcquisition(outcome: .refused(.offline), status: .unavailable(.offline))
            case .real: OpenAPIAcquisition.over(.failure(URLError(.notConnectedToInternet)))
            }
        }
    }

    @Test("a retry is started or refused with the server's reason", arguments: Port.allCases)
    func retry(port: Port) async {
        #expect(await port.accepting().retry(trackID: "t1") == .started)
        #expect(await port.coolingDown().retry(trackID: "t1") == .refused(.coolingDown))
    }

    @Test("a status is about the track that was asked for", arguments: Port.allCases)
    func status(port: Port) async {
        #expect(
            await port.running().status(trackID: "t7")
                == .reported(ServerStatus(trackID: "t7", status: .pending)))
    }

    @Test("with no connection both calls say offline", arguments: Port.allCases)
    func offline(port: Port) async {
        #expect(await port.offline().retry(trackID: "t1") == .refused(.offline))
        #expect(await port.offline().status(trackID: "t1") == .unavailable(.offline))
    }
}
