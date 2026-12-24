import type { AlbumReleaseType } from '@features/search/core/albumPage';
import { releaseTypeText } from '@features/search/core/albumPage';
import type { FeaturedArtist, Hit, HitKind } from '@features/search/core/hit';
import type { RelatedGroup } from '@features/search/core/resultPage';
import type { SuggestionKind } from '@features/search/core/searchQuery';
import { strings } from '@generated/strings';

export function relatedTitle({ relationship, relatedTo }: RelatedGroup): string {
  switch (relationship) {
    case 'library_matches':
      return strings.search.related.libraryMatches.title({ name: relatedTo });
    case 'album_tracks':
      return strings.search.related.albumTracks.title({ name: relatedTo });
    case 'artist_albums':
      return strings.search.related.artistAlbums.title({ name: relatedTo });
    case 'other':
      return strings.search.related.other.title({ name: relatedTo });
  }
}

function kindLabel(kind: HitKind): string {
  switch (kind) {
    case 'track':
      return strings.search.kind.track.title;
    case 'album':
      return strings.search.kind.album.title;
    case 'artist':
      return strings.search.kind.artist.title;
    case 'playlist':
      return strings.search.kind.playlist.title;
    case 'other':
      return strings.search.kind.other.title;
  }
}

export function kindPlural(kind: HitKind): string {
  switch (kind) {
    case 'track':
      return strings.library.chip.tracks.title;
    case 'album':
      return strings.library.chip.albums.title;
    case 'artist':
      return strings.library.chip.artists.title;
    case 'playlist':
      return strings.favorites.group.playlists.title;
    case 'other':
      return strings.search.results.more.title;
  }
}

export function seeAllLabel(kind: HitKind): string | null {
  switch (kind) {
    case 'track':
      return strings.search.results.tracks.seeAll.label;
    case 'album':
      return strings.search.results.albums.seeAll.label;
    case 'artist':
      return strings.search.results.artists.seeAll.label;
    case 'playlist':
    case 'other':
      return null;
  }
}

export function noneFoundText(kind: Exclude<HitKind, 'other' | 'playlist'>): string {
  switch (kind) {
    case 'track':
      return strings.search.results.tracks.empty;
    case 'album':
      return strings.search.results.albums.empty;
    case 'artist':
      return strings.search.results.artists.empty;
  }
}

export function suggestionLabel(kind: SuggestionKind): string {
  switch (kind) {
    case 'artist':
      return strings.search.kind.artist.title;
    case 'track':
      return strings.search.kind.track.title;
    case 'album':
      return strings.search.kind.album.title;
    case 'query':
    case 'other':
      return strings.search.suggestion.query.title;
  }
}

function joinNames([first, ...rest]: readonly string[]): string {
  return rest.reduce((names, name) => strings.search.names.more.body({ names, name }), first ?? '');
}

function withFeaturing(artist: string, guests: readonly FeaturedArtist[]): string {
  const featured = guests.filter((guest) => guest.role === 'featured').map((guest) => guest.name);
  const others = guests.filter((guest) => guest.role !== 'featured').map((guest) => guest.name);
  const named =
    featured.length === 0
      ? artist
      : strings.search.featuring.line.body({ artist, guests: joinNames(featured) });
  return joinNames([named, ...others]);
}

const NO_GUESTS: readonly FeaturedArtist[] = [];

export function hitLine(
  hit: Hit,
  guests: readonly FeaturedArtist[] = hit.kind === 'track' ? hit.featuredArtists : NO_GUESTS,
): string {
  return lineOf(kindLabel(hit.kind), hit, guests);
}

export function albumPageLine(album: Hit, releaseType: AlbumReleaseType | null): string {
  const label = releaseType === null ? kindLabel(album.kind) : releaseTypeText(releaseType);
  return lineOf(label, album, NO_GUESTS);
}

function lineOf(label: string, hit: Hit, guests: readonly FeaturedArtist[]): string {
  return [label, bylineOf(hit, guests), ...albumFacts(hit), textOrNone(hit.details.disambiguation)]
    .filter((part) => part !== null)
    .join(' · ');
}

function textOrNone(text: string | null): string | null {
  return text === '' ? null : text;
}

function bylineOf(hit: Hit, guests: readonly FeaturedArtist[]): string | null {
  const subtitle = textOrNone(hit.subtitle);
  return subtitle === null || hit.kind === 'artist' ? null : withFeaturing(subtitle, guests);
}

function albumFacts(hit: Hit): readonly (string | null)[] {
  if (hit.kind !== 'album') return NO_FACTS;
  return [hit.year === null ? null : String(hit.year), hit.details.secondaryTypes];
}

const NO_FACTS: readonly (string | null)[] = [];

export function hitKey(hit: Hit, index: number): string {
  const source = hit.sources[0];
  const identity = source === undefined ? `${hit.title}-${String(index)}` : source.externalId;
  return `${hit.kind}-${source?.provider ?? 'none'}-${identity}`;
}

export function playlistLabel(title: string, artist: string | null): string {
  return artist === null || artist === '' ? title : `${title} — ${artist}`;
}
