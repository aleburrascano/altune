import type { LibrarySort } from '@features/library/core/libraryView';
import type {
  AddOutcome,
  AlbumGroup,
  ArtistGroup,
  FeaturedArtist,
  FeaturingPage,
  GroupPage,
  Playlist,
  PlaylistDetail,
  PlaylistPage,
  PlayTrack,
  QueueRequest,
  TrackFacts,
  TrackPage,
} from '@features/library/core/types';

export type TrackScope =
  | { readonly by: 'all' }
  | { readonly by: 'album'; readonly identityKey: string }
  | { readonly by: 'artist'; readonly identityKey: string };

export interface PageRequest {
  readonly q: string;
  readonly sort: LibrarySort | null;
  readonly offset: number;
  readonly limit: number;
}

export interface TrackRequest extends PageRequest {
  readonly scope: TrackScope;
}

export interface AlbumRequest extends PageRequest {
  readonly artistKey?: string;
}

export interface LibraryPort {
  tracks(request: TrackRequest, signal?: AbortSignal): Promise<TrackPage>;
  albums(request: AlbumRequest, signal?: AbortSignal): Promise<GroupPage<AlbumGroup>>;
  artists(request: PageRequest, signal?: AbortSignal): Promise<GroupPage<ArtistGroup>>;
  featuring(artist: FeaturedArtist, signal?: AbortSignal): Promise<FeaturingPage>;
  facts(trackId: string, signal?: AbortSignal): Promise<TrackFacts | null>;
  deleteTrack(trackId: string): Promise<void>;
  reacquire(trackId: string): Promise<void>;
  setTrackNumber(trackId: string, trackNumber: number): Promise<void>;
}

export interface PlaylistListRequest {
  readonly q: string;
  readonly sort: 'recent' | 'az';
  readonly offset: number;
  readonly limit: number;
}

export interface PlaylistsPort {
  list(request: PlaylistListRequest, signal?: AbortSignal): Promise<PlaylistPage>;
  detail(playlistId: string, signal?: AbortSignal): Promise<PlaylistDetail>;
  create(name: string, idempotencyKey: string): Promise<Playlist>;
  rename(playlistId: string, name: string): Promise<Playlist>;
  remove(playlistId: string): Promise<void>;
  addTracks(playlistId: string, trackIds: readonly string[]): Promise<AddOutcome>;
  removeTracks(playlistId: string, trackIds: readonly string[]): Promise<number>;
  reorder(playlistId: string, trackIds: readonly string[]): Promise<void>;
}

export interface PlayRequest {
  readonly kind: 'library';
  readonly tracks: readonly PlayTrack[];
}

export interface PlayOutcome {
  readonly started: boolean;
  readonly notice: string | null;
}

export interface NowPlaying {
  readonly trackId: string | null;
  readonly paused: boolean;
}

export interface NowPlayingStore {
  readonly subscribe: (listener: () => void) => () => void;
  readonly getSnapshot: () => NowPlaying;
}

export interface PlaybackPort {
  readonly nowPlaying: NowPlayingStore;
  play(request: PlayRequest): PlayOutcome;
  shuffle(request: PlayRequest): PlayOutcome;
  queue(request: QueueRequest): PlayOutcome;
  warm(trackIds: readonly string[]): void;
}

export type RetryAnswer =
  | { readonly kind: 'started' }
  | { readonly kind: 'refused'; readonly why: string; readonly isGone: boolean };

export interface DownloadsPort {
  retry(trackId: string): Promise<RetryAnswer>;
}

export interface LibraryPorts {
  readonly library: LibraryPort;
  readonly downloads: DownloadsPort;
  readonly playlists: PlaylistsPort;
  readonly playback: PlaybackPort;
  readonly newKey: () => string;
}
