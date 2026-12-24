import type { Credits, ReleaseFacts } from '@features/search/core/enrichment';
import type { FavoriteList, FavoriteRef } from '@features/search/core/favorites';
import type { HitKind, HitSource } from '@features/search/core/hit';
import type { AlbumPage } from '@features/search/core/albumPage';
import type { ArtistPage } from '@features/search/core/artistPage';
import type { HitList } from '@features/search/core/listView';
import type { NewTrack } from '@features/search/core/newTrack';
import type {
  LibraryTrackPage,
  PlayOrigin,
  PlayTrack,
  SavedTrack,
} from '@features/search/core/owned';
import type { SearchPage } from '@features/search/core/resultPage';
import type { HistoryEntry, Suggestion } from '@features/search/core/searchQuery';
import type { UnreleasedHit, UnreleasedList } from '@features/search/core/unreleased';

export interface WrongAlbumReport {
  readonly eventId: string;
  readonly searchId: string | null;
  readonly kind: HitKind;
  readonly provider: string | null;
  readonly externalId: string | null;
  readonly resultSignature: string | null;
}

export interface SearchRequest {
  readonly q: string;
  readonly offset: number;
  readonly limit: number;
  readonly searchId: string | null;
  readonly kinds: readonly HitKind[];
}

export interface SearchPort {
  search(request: SearchRequest, signal?: AbortSignal): Promise<SearchPage>;
  suggest(q: string, signal?: AbortSignal): Promise<readonly Suggestion[]>;
  listHistory(signal?: AbortSignal): Promise<readonly HistoryEntry[]>;
  recordHistory(query: string): Promise<void>;
  clearHistory(): Promise<void>;
  searchUnreleased(q: string, signal?: AbortSignal): Promise<readonly UnreleasedHit[]>;
}

export interface EntityHint {
  readonly title: string;
  readonly artist: string | null;
}

export interface EnrichmentLookup {
  readonly kind: 'track' | 'album';
  readonly title: string;
  readonly subtitle: string | null;
  readonly mbid: string | null;
}

export type LibraryFilter =
  | { readonly by: 'album'; readonly identityKey: string }
  | { readonly by: 'artist'; readonly identityKey: string };

export interface DetailPort {
  albumTracks(source: HitSource, hint: EntityHint, signal?: AbortSignal): Promise<HitList>;
  relatedTracks(source: HitSource, signal?: AbortSignal): Promise<HitList>;
  artistPage(source: HitSource, signal?: AbortSignal): Promise<ArtistPage>;
  albumPage(source: HitSource, signal?: AbortSignal): Promise<AlbumPage | null>;
  artistUnreleased(
    source: HitSource,
    artistName: string,
    q: string,
    signal?: AbortSignal,
  ): Promise<UnreleasedList>;
  releaseFacts(lookup: EnrichmentLookup, signal?: AbortSignal): Promise<ReleaseFacts>;
  credits(lookup: EnrichmentLookup, signal?: AbortSignal): Promise<Credits>;
  reportWrongAlbum(report: WrongAlbumReport): Promise<void>;
  libraryTracks(filter: LibraryFilter, signal?: AbortSignal): Promise<LibraryTrackPage>;
}

export interface FavoritesPort {
  list(signal?: AbortSignal): Promise<FavoriteList>;
  add(ref: FavoriteRef): Promise<void>;
  remove(ref: FavoriteRef): Promise<void>;
}

export interface LibraryPort {
  addTrack(track: NewTrack): Promise<SavedTrack>;
}

export type RetryAnswer =
  | { readonly kind: 'started' }
  | { readonly kind: 'refused'; readonly why: string };

export interface DownloadsPort {
  retry(trackId: string): Promise<RetryAnswer>;
}

export interface PreviewRequest extends PlayOrigin {
  readonly kind: 'preview';
  readonly url: string;
  readonly title: string;
}

export type PlayRequest =
  | { readonly kind: 'library'; readonly tracks: readonly PlayTrack[] }
  | PreviewRequest;

export interface PlayOutcome {
  readonly started: boolean;
  readonly notice: string | null;
}

export interface PlaybackPort {
  play(request: PlayRequest): PlayOutcome;
}

export interface VisibilityEntry {
  readonly isIntersecting: boolean;
  readonly intersectionRatio: number;
}

export interface VisibilityWatch {
  observe(element: Element): void;
  disconnect(): void;
}

export type WatchVisibility = (
  onChange: (entries: readonly VisibilityEntry[]) => void,
  visibleFrom: number,
) => VisibilityWatch;

export interface SearchPorts {
  readonly search: SearchPort;
  readonly detail: DetailPort;
  readonly favorites: FavoritesPort;
  readonly library: LibraryPort;
  readonly downloads: DownloadsPort;
  readonly playback: PlaybackPort;
  readonly newEventId: () => string;
  readonly watchVisibility: WatchVisibility;
}
