export type AcquisitionStatus = 'pending' | 'ready' | 'failed' | 'unknown';

export interface LibraryTrack {
  readonly id: string;
  readonly title: string;
  readonly artist: string;
  readonly album: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
  readonly trackNumber: number | null;
  readonly year: number | null;
  readonly albumKey: string | null;
  readonly artistKey: string | null;
  readonly status: AcquisitionStatus;
  readonly addedAt: string;
  readonly albumArtist: string | null;
  readonly genre: string | null;
  readonly featuredArtists: readonly FeaturedArtist[];
  readonly failureMessage: string | null;
  readonly failureReason: string | null;
}

export interface TrackFacts {
  readonly completedAt: string;
  readonly measuredSeconds: number | null;
  readonly targetSeconds: number | null;
  readonly codec: string | null;
  readonly kbps: number | null;
  readonly storedBytes: number | null;
}

export interface FeaturingPage {
  readonly items: readonly LibraryTrack[];
  readonly total: number;
}

export interface TrackPage {
  readonly items: readonly LibraryTrack[];
  readonly total: number;
  readonly offset: number;
  readonly hasMore: boolean;
}

export interface AlbumGroup {
  readonly key: string;
  readonly identityKey: string;
  readonly album: string;
  readonly artist: string;
  readonly artworkUrl: string | null;
  readonly year: number | null;
  readonly trackCount: number;
}

export interface ArtistGroup {
  readonly key: string;
  readonly identityKey: string;
  readonly artist: string;
  readonly artworkUrl: string | null;
  readonly trackCount: number;
}

export interface GroupPage<Group> {
  readonly items: readonly Group[];
  readonly total: number;
}

export interface Playlist {
  readonly id: string;
  readonly name: string;
  readonly trackCount: number;
  readonly artworkUrls: readonly string[];
  readonly createdAt: string;
  readonly updatedAt: string;
}

export interface PlaylistPage {
  readonly items: readonly Playlist[];
  readonly total: number;
}

export interface PlaylistDetail extends Playlist {
  readonly totalDurationSeconds: number;
  readonly tracks: readonly LibraryTrack[];
}

export interface AddOutcome {
  readonly added: number;
  readonly skipped: number;
}

export interface CreatedPlaylist {
  readonly playlist: Playlist;
  readonly outcome: AddOutcome | null;
  readonly addFailed: boolean;
}

export interface PlayTrack {
  readonly trackId: string;
  readonly title: string;
  readonly artist: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
}

export interface FeaturedArtist {
  readonly name: string | null;
  readonly mbid: string | null;
  readonly deezerId: number | null;
}

export interface QueueRequest {
  readonly where: 'next' | 'last';
  readonly track: PlayTrack;
}
