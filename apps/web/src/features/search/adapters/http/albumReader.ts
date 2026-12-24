import {
  acquisitionStatusOf,
  parseLinks,
  parseRating,
  parseSource,
} from '@features/search/adapters/http/readers';
import type { AlbumAbout, AlbumPage, AlbumReleaseType } from '@features/search/core/albumPage';
import { ALBUM_RELEASE_TYPES } from '@features/search/core/albumPage';
import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { fieldsOf, flagOf, listOf, numberOrNull, textOf, textOrNull } from '@shared/apiClient';
import type { AcquisitionStatus } from '@shared/ui';
import { webUrlOrNull } from '@shared/ui';

function releaseTypeOf(value: unknown): AlbumReleaseType | null {
  return ALBUM_RELEASE_TYPES.find((type) => type === value) ?? null;
}

function parseAbout(value: unknown, at: string): AlbumAbout {
  const fields = fieldsOf(value, at);
  return {
    title: textOf(fields.title, `${at}.title`),
    artists: listOf(fields.artists, `${at}.artists`, textOf),
    year: numberOrNull(fields.year, `${at}.year`),
    releaseType: releaseTypeOf(fields.release_type),
    explicit: flagOf(fields.explicit, `${at}.explicit`),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    label: textOrNull(fields.label, `${at}.label`),
    genres: listOf(fields.genres, `${at}.genres`, textOf),
    rating: parseRating(fields.rating, `${at}.rating`),
    copyright: textOrNull(fields.copyright, `${at}.copyright`),
    sources: listOf(fields.sources, `${at}.sources`, parseSource),
    links: parseLinks(fields.sources, `${at}.sources`),
    identityKey: textOf(fields.identity_key, `${at}.identity_key`),
  };
}

function bylineOf(artists: readonly string[]): string | null {
  return artists.length === 0 ? null : artists.join(', ');
}

function rowKeyOf(sources: Hit['sources']): string | null {
  const first = sources[0];
  return first === undefined ? null : `${first.provider}:${first.externalId}`;
}

interface OwnedTrack {
  readonly trackId: string;
  readonly status: AcquisitionStatus;
}

function parseOwned(value: unknown, at: string): OwnedTrack | null {
  if (value === undefined || value === null) return null;
  const fields = fieldsOf(value, at);
  return {
    trackId: textOf(fields.track_id, `${at}.track_id`),
    status: acquisitionStatusOf(fields.status),
  };
}

function trackReader(about: AlbumAbout) {
  return function parseTrack(value: unknown, at: string): Hit {
    const fields = fieldsOf(value, at);
    const sources = listOf(fields.sources, `${at}.sources`, parseSource);
    const owned = parseOwned(fields.owned, `${at}.owned`);
    return {
      kind: 'track',
      title: textOf(fields.title, `${at}.title`),
      subtitle: bylineOf(listOf(fields.artists, `${at}.artists`, textOf)),
      imageUrl: about.imageUrl,
      identityKey: rowKeyOf(sources),
      favoriteKey: '',
      sources,
      year: about.year,
      durationSeconds: numberOrNull(fields.duration_seconds, `${at}.duration_seconds`),
      explicit: flagOf(fields.explicit, `${at}.explicit`),
      album: about.title,
      isrc: null,
      genre: null,
      mbid: null,
      trackNumber: numberOrNull(fields.track_number, `${at}.track_number`),
      previewUrl: null,
      featuredArtists: [],
      links: parseLinks(fields.sources, `${at}.sources`),
      details: NO_DETAILS,
      hasLyrics: false,
      inLibrary: owned !== null,
      collapsedArtists: 0,
      trackCount: null,
      recordType: 'unknown',
      ownedTrackId: owned?.trackId ?? null,
      ownedStatus: owned?.status ?? null,
      ownedCount: null,
      resultSignature: null,
      confidence: null,
    };
  };
}

export function parseAlbumPage(value: unknown): AlbumPage {
  const at = 'album-page';
  const fields = fieldsOf(value, at);
  const about = parseAbout(fields.album, `${at}.album`);
  return { about, tracks: listOf(fields.tracks, `${at}.tracks`, trackReader(about)) };
}
