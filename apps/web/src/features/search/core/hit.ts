export type HitKind = 'track' | 'album' | 'artist' | 'other';

export type RecordType = 'album' | 'single' | 'ep' | 'compilation' | 'unknown';

export type OwnedStatus = 'pending' | 'ready' | 'failed' | 'unknown';

export interface HitSource {
  readonly provider: string;
  readonly externalId: string;
}

export interface Hit {
  readonly kind: HitKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly imageUrl: string | null;
  readonly identityKey: string | null;
  readonly favoriteKey: string;
  readonly sources: readonly HitSource[];
  readonly year: number | null;
  readonly durationSeconds: number | null;
  readonly explicit: boolean | null;
  readonly album: string | null;
  readonly isrc: string | null;
  readonly genre: string | null;
  readonly mbid: string | null;
  readonly trackNumber: number | null;
  readonly previewUrl: string | null;
  readonly featuredArtists: readonly string[];
  readonly trackCount: number | null;
  readonly recordType: RecordType;
  readonly ownedTrackId: string | null;
  readonly ownedStatus: OwnedStatus | null;
  readonly ownedCount: number | null;
  readonly resultSignature: string | null;
  readonly confidence: string | null;
}

export interface HitSection {
  readonly kind: HitKind;
  readonly hasMore: boolean;
  readonly items: readonly Hit[];
}

export interface SearchProviderOutcome {
  readonly provider: string;
  readonly status: string;
}

export interface SearchPage {
  readonly providers: readonly SearchProviderOutcome[];
  readonly query: string;
  readonly offset: number;
  readonly hasMore: boolean;
  readonly total: number;
  readonly partial: boolean;
  readonly searchId: string | null;
  readonly correctedQuery: string | null;
  readonly originalQuery: string | null;
  readonly topResult: Hit | null;
  readonly sections: readonly HitSection[];
  readonly results: readonly Hit[];
}

export type SuggestionKind = 'artist' | 'track' | 'album' | 'query' | 'other';

export interface Suggestion {
  readonly text: string;
  readonly kind: SuggestionKind;
}

export interface HistoryEntry {
  readonly query: string;
  readonly executedAt: string;
}

export interface FavoriteEntry {
  readonly key: string;
  readonly kind: HitKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly imageUrl: string | null;
}

export interface FavoriteRef {
  readonly kind: HitKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly imageUrl: string | null;
}

export type ProviderOutcome = 'ok' | 'pending' | 'failed';

export interface HitList {
  readonly items: readonly Hit[];
  readonly outcome: ProviderOutcome;
}

export interface ArtistContent {
  readonly topTracks: HitList;
  readonly albums: HitList;
}

export interface UnreleasedVersion {
  readonly title: string;
  readonly label: string | null;
  readonly quality: string | null;
}

export interface UnreleasedHit {
  readonly identityKey: string;
  readonly title: string;
  readonly artistName: string | null;
  readonly coverUrl: string | null;
  readonly releaseDate: string | null;
  readonly quality: string | null;
  readonly versions: readonly UnreleasedVersion[];
  readonly openUrl: string | null;
  readonly openHost: string | null;
  readonly offStreaming: boolean;
  readonly geniusUrl: string | null;
  readonly hasMedia: boolean | null;
  readonly bestVersionTitle: string | null;
  readonly audioLinks: readonly HitSource[];
  readonly ownedTrackId: string | null;
  readonly ownedStatus: OwnedStatus | null;
}

export interface UnreleasedList {
  readonly items: readonly UnreleasedHit[];
  readonly pending: boolean;
}

export interface MusicBrainzEnrichment {
  readonly year: number | null;
}

export interface DeezerEnrichment {
  readonly featuredArtists: readonly string[];
}

export interface WrongAlbumReport {
  readonly eventId: string;
  readonly searchId: string | null;
  readonly kind: HitKind;
  readonly provider: string | null;
  readonly externalId: string | null;
  readonly resultSignature: string | null;
}

export interface LibraryTrack {
  readonly id: string;
  readonly title: string;
  readonly artist: string;
  readonly album: string | null;
  readonly durationSeconds: number | null;
  readonly status: OwnedStatus;
}

export interface LibraryTrackPage {
  readonly items: readonly LibraryTrack[];
  readonly total: number;
  readonly hasMore: boolean;
}

export interface SavedTrack {
  readonly id: string;
  readonly status: OwnedStatus;
}
