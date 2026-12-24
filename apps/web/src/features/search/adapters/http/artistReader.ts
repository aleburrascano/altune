import { parseFoundItem } from '@features/search/adapters/http/findReader';
import { parseRating } from '@features/search/adapters/http/readers';
import type {
  ArtistAbout,
  ArtistPage,
  ArtistSection,
  ArtistSectionKind,
} from '@features/search/core/artistPage';
import { ARTIST_SECTION_KINDS } from '@features/search/core/artistPage';
import { fieldsOf, listOf, listOrNone, numberOrNull, textOf, textOrNull } from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

function kindOf(value: unknown): ArtistSectionKind | null {
  return ARTIST_SECTION_KINDS.find((kind) => kind === value) ?? null;
}

function parseAbout(value: unknown, at: string): ArtistAbout {
  const fields = fieldsOf(value, at);
  return {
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
