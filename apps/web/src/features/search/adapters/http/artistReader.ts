import { parseFoundItem } from '@features/search/adapters/http/findReader';
import type {
  ArtistAbout,
  ArtistPage,
  ArtistRating,
  ArtistSection,
  ArtistSectionKind,
} from '@features/search/core/artistPage';
import { ARTIST_SECTION_KINDS } from '@features/search/core/artistPage';
import {
  fieldsOf,
  listOf,
  listOrNone,
  numberOf,
  numberOrNull,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

function kindOf(value: unknown): ArtistSectionKind | null {
  return ARTIST_SECTION_KINDS.find((kind) => kind === value) ?? null;
}

function parseRating(value: unknown, at: string): ArtistRating | null {
  if (value === undefined || value === null) return null;
  const fields = fieldsOf(value, at);
  return {
    value: numberOf(fields.value, `${at}.value`),
    votes: numberOf(fields.votes, `${at}.votes`),
  };
}

function parseAbout(value: unknown, at: string): ArtistAbout {
  const fields = fieldsOf(value, at);
  return {
    name: textOf(fields.name, `${at}.name`),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    description: textOrNull(fields.description, `${at}.description`),
    audience: textOrNull(fields.audience, `${at}.audience`),
    views: numberOrNull(fields.views, `${at}.views`),
    area: textOrNull(fields.area, `${at}.area`),
    genres: listOf(fields.genres, `${at}.genres`, textOf),
    rating: parseRating(fields.rating, `${at}.rating`),
  };
}

interface RawSection {
  readonly kind: ArtistSectionKind | null;
  readonly items: ArtistSection['items'];
}

interface KnownSection extends RawSection {
  readonly kind: ArtistSectionKind;
}

function parseSection(value: unknown, at: string): RawSection {
  const fields = fieldsOf(value, at);
  return {
    kind: kindOf(fields.kind),
    items: listOrNone(fields.items, `${at}.items`, parseFoundItem),
  };
}

export function parseArtistPage(value: unknown): ArtistPage {
  const at = 'artist-page';
  const fields = fieldsOf(value, at);
  const partial = listOf(fields.partial, `${at}.partial`, (kind) => kindOf(kind));
  const sections = listOf(fields.sections, `${at}.sections`, parseSection)
    .filter((section): section is KnownSection => section.kind !== null)
    .map(({ kind, items }): ArtistSection => ({ kind, items, partial: partial.includes(kind) }));
  return { about: parseAbout(fields.artist, `${at}.artist`), sections };
}
