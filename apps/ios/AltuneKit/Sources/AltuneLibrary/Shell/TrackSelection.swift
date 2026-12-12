import AltuneShared
import Foundation
import Observation

@MainActor
@Observable
public final class TrackSelection {
    public private(set) var selected: Set<String> = []
    public private(set) var isDeleting = false
    public private(set) var failure: String?

    @ObservationIgnored public var onDeleted: (@MainActor (Set<String>) -> Void)?

    @ObservationIgnored private let bulk: BulkDelete
    @ObservationIgnored private let signals: LibrarySignals

    init(
        library: any LibraryContentServer,
        clock: any WallClock,
        signals: LibrarySignals = .silent
    ) {
        bulk = BulkDelete(library: library, clock: clock)
        self.signals = signals
    }

    public var count: Int { selected.count }
    public var isSelecting: Bool { !selected.isEmpty }

    public func isSelected(_ trackID: String) -> Bool {
        selected.contains(trackID)
    }

    public func toggle(_ trackID: String) {
        guard !isDeleting else { return }
        if !selected.insert(trackID).inserted { selected.remove(trackID) }
    }

    public func select(all trackIDs: [String]) {
        guard !isDeleting else { return }
        selected = Set(trackIDs)
    }

    public func toggleAll(of trackIDs: [String]) {
        guard !isDeleting else { return }
        let all = Set(trackIDs)
        selected = !all.isEmpty && selected.isSuperset(of: all) ? [] : all
    }

    public func clear() {
        guard !isDeleting else { return }
        selected = []
        failure = nil
    }

    public func keep(only trackIDs: Set<String>) {
        guard !isDeleting else { return }
        selected.formIntersection(trackIDs)
    }

    public func deleteSelected() async {
        guard isSelecting, !isDeleting else { return }
        isDeleting = true
        failure = nil
        defer { isDeleting = false }
        let requested = selected.sorted()
        let finish = signals.selectionDelete(requested.count)
        let result = await bulk.run(requested)
        let gone = Set(result.deletedIDs)
        finish(gone.count, requested.count - gone.count)
        selected.subtract(gone)
        failure = LibraryDisplay.bulkDeleteFailure(result)
        if !gone.isEmpty { onDeleted?(gone) }
    }
}
