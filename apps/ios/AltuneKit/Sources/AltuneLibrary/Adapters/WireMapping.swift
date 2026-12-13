import AltuneAPI
import Foundation

typealias Wire = Components.Schemas

enum WireMapping {
    static func track(_ wire: Wire.TrackDTO) -> LibraryEntry {
        LibraryEntry(
            id: wire.id,
            title: wire.title,
            artist: wire.artist,
            album: wire.album,
            artworkURL: webURL(wire.artworkUrl),
            durationSeconds: wire.durationSeconds.flatMap(seconds),
            status: status(wire.acquisitionStatus),
            addedAt: wire.addedAt,
            albumArtist: wire.albumArtist,
            albumIdentityKey: wire.albumIdentityKey,
            artistIdentityKey: wire.artistIdentityKey
        )
    }

    static func facts(_ wire: Wire.AcquisitionFactsResponse) -> TrackFacts {
        TrackFacts(
            completedAt: wire.completedAt,
            measuredSeconds: wire.measuredSeconds,
            targetSeconds: wire.targetSeconds,
            codec: wire.sourceCodec,
            kbps: wire.sourceKbps,
            storedBytes: wire.storedBytes
        )
    }

    static func trackPage(_ wire: Wire.ListTracksResponse) -> TrackPage {
        TrackPage(
            items: wire.items.map(track),
            total: wire.total,
            offset: wire.offset,
            hasMore: wire.hasMore
        )
    }

    static func album(_ wire: Wire.AlbumGroupDTO) -> AlbumGroup {
        AlbumGroup(
            key: wire.key,
            identityKey: wire.identityKey,
            album: wire.album,
            artist: wire.artist,
            artworkURL: webURL(wire.artworkUrl),
            year: wire.year,
            trackCount: wire.trackCount
        )
    }

    static func artist(_ wire: Wire.ArtistGroupDTO) -> ArtistGroup {
        ArtistGroup(
            key: wire.key,
            identityKey: wire.identityKey,
            artist: wire.artist,
            artworkURL: webURL(wire.artworkUrl),
            trackCount: wire.trackCount
        )
    }

    static func playlist(_ wire: Wire.PlaylistResponse) -> Playlist {
        Playlist(
            id: wire.id,
            name: wire.name,
            trackCount: wire.trackCount,
            artworkURLs: wire.previewArtworkUrls.compactMap { webURL($0) },
            createdAt: wire.createdAt,
            updatedAt: wire.updatedAt
        )
    }

    static func detail(_ wire: Wire.PlaylistDetailResponse) -> PlaylistDetail {
        PlaylistDetail(
            playlist: Playlist(
                id: wire.id,
                name: wire.name,
                trackCount: wire.trackCount,
                artworkURLs: wire.previewArtworkUrls.compactMap { webURL($0) },
                createdAt: wire.createdAt,
                updatedAt: wire.updatedAt
            ),
            totalDurationSeconds: seconds(wire.totalDurationSeconds) ?? 0,
            tracks: wire.tracks.map(track)
        )
    }

    private static func status(_ wire: Wire.AcquisitionStatusName) -> AcquisitionStatus {
        switch wire {
        case .pending: return .pending
        case .ready: return .ready
        case .failed: return .failed
        }
    }

    private static func seconds(_ value: Double) -> Int? {
        value.isFinite && value >= 0 && value < Double(Int32.max) ? Int(value.rounded()) : nil
    }

    private static func webURL(_ raw: String?) -> URL? {
        guard let raw, let url = URL(string: raw), let scheme = url.scheme?.lowercased(),
            scheme == "https" || scheme == "http", url.host?.isEmpty == false
        else { return nil }
        return url
    }
}
