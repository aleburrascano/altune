import AltuneLibrary
import AltuneOffline
import AltunePlayerWiring
import AltuneTelemetry
import Observation

@MainActor
@Observable
final class OfflineControls {
    let service: OfflineService
    private(set) var bytes: Int64 = 0
    private(set) var lastRemoval: WipeOutcome?
    private(set) var isRemoving = false
    var alert: OfflineAlert?

    private let telemetry: TelemetryRecorder
    @ObservationIgnored private let journeys: OfflineJourneys

    init(service: OfflineService, telemetry: TelemetryRecorder = .silent) {
        self.service = service
        self.telemetry = telemetry
        let journeys = OfflineJourneys(recorder: telemetry)
        self.journeys = journeys
        service.onSettled = { journeys.settled($0) }
        service.onRemoved = { journeys.dropped($0) }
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
            let batch = service.pinMany([trackID])
            beginSave(count: 1, batch: batch)
            alert = OfflineAlert.refusal(batch.refused, requested: 1)
        case .remove:
            let journey = telemetry.begin { ClientEvent.beginRemoveRequested(env: $0) }
            let removed = service.unpin(trackID)
            if !removed {
                alert = OfflineAlert.removeFailed(requested: 1, failed: 1)
            }
            telemetry.record(
                OfflineEvents.removeFinished(journey, requested: 1, failed: removed ? 0 : 1))
        }
    }

    func save(_ trackIDs: [String]) {
        let batch = service.pinMany(trackIDs)
        beginSave(count: trackIDs.count, batch: batch)
        alert = OfflineAlert.refusal(batch.refused, requested: trackIDs.count)
    }

    func remove(_ trackIDs: [String]) async {
        let journey = telemetry.begin { ClientEvent.beginRemoveRequested(env: $0) }
        let result = await service.unpinMany(trackIDs)
        alert = OfflineAlert.removeFailed(requested: result.requested, failed: result.failed)
        telemetry.record(
            OfflineEvents.removeFinished(
                journey, requested: result.requested, failed: result.failed))
    }

    private func beginSave(count: Int, batch: PinBatchResult) {
        let saved = service.pinnedBytes()
        let free = service.freeBytes()
        if batch.refused != nil {
            journeys.refused(count: count, savedBytes: saved, freeBytes: free)
        } else {
            journeys.requested(
                batch.queuedIDs, count: count, savedBytes: saved, freeBytes: free)
        }
    }

    func storageShown() {
        journeys.storageShown()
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
