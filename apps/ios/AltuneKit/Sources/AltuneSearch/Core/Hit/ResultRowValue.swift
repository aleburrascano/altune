import Foundation

public struct ResultRowValue: Equatable, Sendable, Identifiable {
    public struct Play: Equatable, Sendable {
        public let text: String
        public let label: String
    }

    public struct Save: Equatable, Sendable {
        public let text: String
        public let label: String
        public let isEnabled: Bool
        public let state: SaveState
        public let explanation: String
    }

    public struct Favorite: Equatable, Sendable {
        public let text: String
        public let label: String
        public let isOn: Bool
        public let isEnabled: Bool
        public let isWorking: Bool
    }

    public let id: String
    public let hit: Hit
    public let title: String
    public let line: String
    public let imageURL: URL?
    public let isRound: Bool
    public let libraryNote: String?
    public let detail: DetailTarget?
    public let play: Play?
    public let save: Save?
    public let favorite: Favorite
    public let error: String?
}
