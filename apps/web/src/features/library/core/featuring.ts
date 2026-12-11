import type { FeaturedArtist } from '@features/library/core/types';
import { strings } from '@generated/strings';

const NAME_PARAM = 'name';
const MBID_PARAM = 'mbid';
const DEEZER_PARAM = 'deezer_id';
const DIGITS = /^[0-9]+$/;

function textParam(search: URLSearchParams, key: string): string | null {
  const value = search.get(key)?.trim() ?? '';
  return value === '' ? null : value;
}

function deezerIdParam(search: URLSearchParams): number | null {
  const raw = search.get(DEEZER_PARAM);
  if (raw === null || !DIGITS.test(raw)) return null;
  const id = Number(raw);
  return Number.isSafeInteger(id) && id > 0 ? id : null;
}

export function featuredArtistOf(search: URLSearchParams): FeaturedArtist | null {
  const artist: FeaturedArtist = {
    name: textParam(search, NAME_PARAM),
    mbid: textParam(search, MBID_PARAM),
    deezerId: deezerIdParam(search),
  };
  return artist.name === null && artist.mbid === null && artist.deezerId === null ? null : artist;
}

export function featuringKey(artist: FeaturedArtist): string {
  if (artist.mbid !== null) return `mbid:${artist.mbid}`;
  if (artist.deezerId !== null) return `dz:${String(artist.deezerId)}`;
  return `name:${artist.name ?? ''}`;
}

export function featuringTitle(artist: FeaturedArtist): string {
  return artist.name ?? strings.library.featuring.thisArtist.title;
}
