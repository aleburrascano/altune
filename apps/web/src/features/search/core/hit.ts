export type HitKind = 'track' | 'album' | 'artist' | 'playlist' | 'other';

export type RecordType = 'album' | 'single' | 'ep' | 'compilation' | 'unknown';

export type AcquisitionStatus = 'pending' | 'ready' | 'failed' | 'unknown';

export interface HitSource {
  readonly provider: string;
  readonly externalId: string;
}

export interface SourceLink {
  readonly provider: string;
  readonly url: string;
}

export type FeaturedRole = 'featured' | 'unknown';

export interface FeaturedArtist {
  readonly name: string;
  readonly role: FeaturedRole;
}

export interface HitDetails {
  readonly disambiguation: string | null;
  readonly composer: string | null;
  readonly copyright: string | null;
  readonly discNumber: number | null;
  readonly recordLabel: string | null;
  readonly releaseDate: string | null;
  readonly secondaryTypes: string | null;
  readonly tags: string | null;
  readonly area: string | null;
  readonly artistType: string | null;
  readonly bio: string | null;
  readonly fanCount: number | null;
}

export const NO_DETAILS: HitDetails = {
  disambiguation: null,
  composer: null,
  copyright: null,
  discNumber: null,
  recordLabel: null,
  releaseDate: null,
  secondaryTypes: null,
  tags: null,
  area: null,
  artistType: null,
  bio: null,
  fanCount: null,
};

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
  readonly featuredArtists: readonly FeaturedArtist[];
  readonly links: readonly SourceLink[];
  readonly details: HitDetails;
  readonly hasLyrics: boolean;
  readonly inLibrary: boolean;
  readonly collapsedArtists: number;
  readonly trackCount: number | null;
  readonly recordType: RecordType;
  readonly ownedTrackId: string | null;
  readonly ownedStatus: AcquisitionStatus | null;
  readonly ownedCount: number | null;
  readonly resultSignature: string | null;
  readonly confidence: string | null;
}
