import AltuneLibrary
import AltuneOffline
import Observation

@MainActor
@Observable
final class OfflineControls {
    let service: OfflineService
    private(set) var bytes: Int64 = 0
    private(set) var lastRemoval: WipeOutcome?
    private(set) var isRemoving = false
    var alert: OfflineAlert?

    init(service: OfflineService) {
        self.service = service
    }

    var stats: DownloadStats {
        let ready = service.entries.values.filter { $0.status == .ready }.count
        return DownloadStats(readyCount: ready, bytes: bytes)
    }

    func display(for trackID: String) -> SavedStatusDisplay {
        SavedStatusDisplay.of(service.entries[trackID]?.status)
    }

    func eligibility(of tracks: [LibraryEntry]) -> OfflineEligibility {
        let ready = tracks.filter { $0.status == .ready }.map(\.id)
        return OfflineEligibility(readyIDs: ready) { [service] in service.entries[$0]?.status }
    }

    func refreshBytes() {
        bytes = service.pinnedBytes()
    }

    func toggle(_ trackID: String) {
        switch display(for: trackID).menuAction {
        case .save:
            alert = OfflineAlert.refusal(service.pin(trackID), requested: 1)
        case .remove:
            if !service.unpin(trackID) {
                alert = OfflineAlert.removeFailed(requested: 1, failed: 1)
            }
        }
    }

    func save(_ trackIDs: [String]) {
        alert = OfflineAlert.refusal(service.pinMany(trackIDs).refused, requested: trackIDs.count)
    }

    func remove(_ trackIDs: [String]) async {
        let result = await service.unpinMany(trackIDs)
        alert = OfflineAlert.removeFailed(requested: result.requested, failed: result.failed)
    }

    func apply(_ eligibility: OfflineEligibility) async {
        if eligibility.allSaved {
            await remove(eligibility.downloadableIDs)
        } else {
            save(eligibility.downloadableIDs)
        }
    }

    @discardableResult
    func removeAll() async -> WipeOutcome? {
        guard !isRemoving else { return nil }
        isRemoving = true
        let outcome = await service.unpinAll()
        lastRemoval = outcome
        refreshBytes()
        isRemoving = false
        return outcome
    }

    func removalMatchesUsage(_ outcome: WipeOutcome) -> Bool {
        (outcome == .allRemoved) == (bytes == 0)
    }
}
