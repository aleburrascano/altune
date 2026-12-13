import {
  optionalFields,
  ownedStatusOf,
  parseFeaturedArtist,
  parseHitList,
  parseLinks,
} from '@features/search/adapters/http/hitDecode';
import type {
  ArtistContent,
  DeezerEnrichment,
  FeaturedArtist,
  HitSource,
  LibraryTrack,
  LibraryTrackPage,
  MusicBrainzEnrichment,
  OwnedStatus,
  SavedTrack,
  UnreleasedHit,
  UnreleasedList,
  UnreleasedVersion,
} from '@features/search/core/hit';
import {
  fieldsOf,
  flagOf,
  flagOrNull,
  listOf,
  listOrNone,
  numberOf,
  numberOrNull,
  oneOf,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

const NO_NAMES: readonly string[] = [];
const NO_ARTISTS: readonly FeaturedArtist[] = [];
const ACQUISITION_STATUSES: readonly OwnedStatus[] = ['pending', 'ready', 'failed', 'unknown'];

function acquisitionOf(value: unknown): OwnedStatus {
  return oneOf(value, ACQUISITION_STATUSES, 'unknown');
}

function parseVersion(value: unknown, at: string): UnreleasedVersion {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields.extras, `${at}.extras`);
  return {
    title: textOf(fields.title, `${at}.title`),
    label: textOrNull(fields.label, `${at}.label`),
    quality: textOrNull(fields.quality, `${at}.quality`),
    openUrl: webUrlOrNull(textOrNull(fields.open_url, `${at}.open_url`)),
    openHost: textOrNull(fields.open_host, `${at}.open_host`),
    audioLinks: parseLinks(fields.audio_links, `${at}.audio_links`),
    durationSeconds: numberOrNull(extras.duration, `${at}.extras.duration`),
    releaseDate: textOrNull(extras.release_date, `${at}.extras.release_date`),
  };
}

function artistNameOf(value: unknown, at: string): string | null {
  if (value === undefined || value === null) return null;
  return textOf(fieldsOf(value, at).name, `${at}.name`);
}

const AUDIO_PROVIDER = /^[a-z][a-z0-9]{1,31}$/;

function parseAudioLinks(value: unknown, at: string): readonly HitSource[] {
  if (!Array.isArray(value)) return [];
  const links: HitSource[] = [];
  value.forEach((item: unknown, index) => {
    if (typeof item !== 'object' || item === null) return;
    const fields = fieldsOf(item, `${at}[${String(index)}]`);
    const provider = fields.provider;
    const externalId = fields.external_id;
    const url = fields.url;
    if (typeof provider !== 'string' || !AUDIO_PROVIDER.test(provider)) return;
    if (typeof externalId !== 'string' || externalId === '') return;
    if (typeof url !== 'string' || url === '') return;
    links.push({ provider, externalId });
  });
  return links;
}

function parseUnreleasedHit(value: unknown, at: string): UnreleasedHit {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields.extras, `${at}.extras`);
  return {
    geniusUrl: webUrlOrNull(textOrNull(fields.genius_url, `${at}.genius_url`)),
    hasMedia: flagOrNull(fields.has_media, `${at}.has_media`),
    bestVersionTitle: textOrNull(fields.best_version_title, `${at}.best_version_title`),
    audioLinks: parseAudioLinks(fields.audio_links, `${at}.audio_links`),
    ownedTrackId: textOrNull(extras.owned_track_id, `${at}.extras.owned_track_id`),
    ownedStatus: ownedStatusOf(extras, `${at}.extras`),
    identityKey: textOf(fields.identity_key, `${at}.identity_key`),
    title: textOf(fields.title, `${at}.title`),
    artistName: artistNameOf(fields.artist, `${at}.artist`),
    coverUrl: webUrlOrNull(textOrNull(fields.cover_url, `${at}.cover_url`)),
    releaseDate: textOrNull(fields.release_date, `${at}.release_date`),
    quality: textOrNull(fields.quality, `${at}.quality`),
    versions: listOrNone(fields.versions, `${at}.versions`, parseVersion),
    openUrl: webUrlOrNull(textOrNull(fields.open_url, `${at}.open_url`)),
    openHost: textOrNull(fields.open_host, `${at}.open_host`),
    offStreaming: flagOf(fields.off_streaming, `${at}.off_streaming`),
  };
}

export function parseUnreleasedSearch(value: unknown): readonly UnreleasedHit[] {
  const fields = fieldsOf(value, 'unreleased');
  return listOrNone(fields.items, 'unreleased.items', parseUnreleasedHit);
}

export function parseUnreleasedList(value: unknown): UnreleasedList {
  const fields = fieldsOf(value, 'unreleased');
  return {
    items: listOrNone(fields.items, 'unreleased.items', parseUnreleasedHit),
    pending: flagOf(fields.pending, 'unreleased.pending'),
  };
}

export function parseArtistContent(value: unknown): ArtistContent {
  const fields = fieldsOf(value, 'artist-content');
  return {
    topTracks: parseHitList(fields.top_tracks, 'artist-content.top_tracks'),
    albums: parseHitList(fields.albums, 'artist-content.albums'),
  };
}

function parseLibraryTrack(value: unknown, at: string): LibraryTrack {
  const fields = fieldsOf(value, at);
  return {
    id: textOf(fields.id, `${at}.id`),
    title: textOf(fields.title, `${at}.title`),
    artist: textOf(fields.artist, `${at}.artist`),
    album: textOrNull(fields.album, `${at}.album`),
    durationSeconds: numberOrNull(fields.duration_seconds, `${at}.duration_seconds`),
    status: acquisitionOf(fields.acquisition_status),
  };
}

export function parseLibraryTrackPage(value: unknown): LibraryTrackPage {
  const fields = fieldsOf(value, 'tracks');
  return {
    items: listOf(fields.items, 'tracks.items', parseLibraryTrack),
    total: numberOf(fields.total, 'tracks.total'),
    hasMore: flagOf(fields.has_more, 'tracks.has_more'),
  };
}

export function parseSavedTrack(value: unknown): SavedTrack {
  const fields = fieldsOf(value, 'track');
  return {
    id: textOf(fields.id, 'track.id'),
    status: acquisitionOf(fields.acquisition_status),
  };
}

export function parseMusicBrainz(value: unknown): MusicBrainzEnrichment {
  const fields = fieldsOf(value, 'enrichment');
  const year = numberOrNull(fields.year, 'enrichment.year');
  const has = flagOf(fields.has_content, 'enrichment.has_content');
  const rating = numberOrNull(fields.rating, 'enrichment.rating');
  return {
    year: has && year !== null && year > 0 ? year : null,
    genres: has ? listOrNone(fields.genres, 'enrichment.genres', textOf) : NO_NAMES,
    rating: has && rating !== null && rating > 0 ? rating : null,
    ratingVotes: numberOrNull(fields.rating_votes, 'enrichment.rating_votes') ?? 0,
    primaryType: has ? textOrNull(fields.primary_type, 'enrichment.primary_type') : null,
    secondaryTypes: has
      ? listOrNone(fields.secondary_types, 'enrichment.secondary_types', textOf)
      : NO_NAMES,
    artworkUrl: has ? webUrlOrNull(textOrNull(fields.artwork_url, 'enrichment.artwork_url')) : null,
    degraded: flagOrNull(fields.degraded, 'enrichment.degraded') ?? false,
  };
}

export function parseDeezer(value: unknown): DeezerEnrichment {
  const fields = fieldsOf(value, 'deezer-enrichment');
  const has = flagOf(fields.has_content, 'deezer-enrichment.has_content');
  return {
    featuredArtists: has
      ? listOrNone(
          fields.featured_artists,
          'deezer-enrichment.featured_artists',
          parseFeaturedArtist,
        )
      : NO_ARTISTS,
    genres: has ? listOrNone(fields.genres, 'deezer-enrichment.genres', textOf) : NO_NAMES,
    label: has ? textOrNull(fields.label, 'deezer-enrichment.label') : null,
    explicit: has && flagOrNull(fields.explicit, 'deezer-enrichment.explicit') === true,
    degraded: flagOrNull(fields.degraded, 'deezer-enrichment.degraded') ?? false,
  };
}
