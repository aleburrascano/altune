import AltuneShared
import Foundation
import Observation

/// Multi-select over a list of tracks and the bulk delete of what is selected. Whether the
/// person confirmed is the screen's question; `deleteSelected` is only called after a yes.
@MainActor
@Observable
public final class TrackSelection {
    public private(set) var selected: Set<String> = []
    public private(set) var isDeleting = false
    public private(set) var failure: String?

    @ObservationIgnored public var onDeleted: (@MainActor (Set<String>) -> Void)?

    @ObservationIgnored private let bulk: BulkDelete

    init(library: any LibraryContentServer, clock: any WallClock) {
        bulk = BulkDelete(library: library, clock: clock)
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

    /// Selects the rows shown, or none when they are all chosen already. Only the pages loaded
    /// count; the screen says "selected" for what it shows.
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

    /// Keeps the selection that is still in the list after a reload.
    public func keep(only trackIDs: Set<String>) {
        guard !isDeleting else { return }
        selected.formIntersection(trackIDs)
    }

    public func deleteSelected() async {
        guard isSelecting, !isDeleting else { return }
        isDeleting = true
        failure = nil
        defer { isDeleting = false }
        let result = await bulk.run(selected.sorted())
        let gone = Set(result.deletedIDs)
        selected.subtract(gone)
        failure = LibraryDisplay.bulkDeleteFailure(result)
        if !gone.isEmpty { onDeleted?(gone) }
    }
}
