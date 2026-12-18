import {
  hitKey,
  hitLine,
  kindPlural,
  noneFoundText,
  playlistLabel,
  relatedTitle,
  seeAllLabel,
  suggestionLabel,
} from '@features/search/core/display';
import { NO_DETAILS } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const THIRD_ROW = 2;

describe('the words a result is shown with', () => {
  it('words the kind, with a fallback for one it does not know', () => {
    expect(hitLine(hitOf({ kind: 'other', subtitle: null }))).toBe('Result');
    expect(kindPlural('album')).toBe('Albums');
    expect(kindPlural('other')).toBe('More results');
  });

  it('describes a track with its guests, an album with its year and an artist alone', () => {
    expect(hitLine(hitOf({ featuredArtists: [{ name: 'Bo', role: 'featured' }] }))).toBe(
      'Song · Ada Artist feat. Bo',
    );
    expect(hitLine(hitOf({ kind: 'album', title: 'Dawn', year: 1999 }))).toBe(
      'Album · Ada Artist · 1999',
    );
    expect(hitLine(hitOf({ kind: 'artist' }))).toBe('Artist');
  });

  it('names the guests by role, the featured ones first', () => {
    const hit = hitOf({
      featuredArtists: [
        { name: 'Bo', role: 'featured' },
        { name: 'Cy', role: 'unknown' },
        { name: 'Di', role: 'featured' },
        { name: 'Ed', role: 'unknown' },
      ],
    });

    expect(hitLine(hit)).toBe('Song · Ada Artist feat. Bo, Di, Cy, Ed');
  });

  it('names guests only on a track, unless given', () => {
    const guests = [{ name: 'Bo', role: 'featured' }] as const;

    expect(hitLine(hitOf({ kind: 'album', featuredArtists: guests }))).toBe('Album · Ada Artist');
    expect(hitLine(hitOf({ kind: 'album' }), guests)).toBe('Album · Ada Artist feat. Bo');
  });

  it('leaves out an empty subtitle, and the year and type of anything but an album', () => {
    const typed = { ...NO_DETAILS, secondaryTypes: 'Live' };

    expect(hitLine(hitOf({ subtitle: '' }))).toBe('Song');
    expect(hitLine(hitOf({ year: 1999, details: typed }))).toBe('Song · Ada Artist');
    expect(hitLine(hitOf({ kind: 'album', details: typed }))).toBe('Album · Ada Artist · Live');
  });

  it('adds the disambiguation when there is one', () => {
    expect(hitLine(hitOf({ details: { ...NO_DETAILS, disambiguation: 'live' } }))).toBe(
      'Song · Ada Artist · live',
    );
    expect(hitLine(hitOf({ details: { ...NO_DETAILS, disambiguation: '' } }))).toBe(
      'Song · Ada Artist',
    );
  });

  it.each([
    ['track', strings.search.kind.track.title, strings.library.chip.tracks.title],
    ['album', strings.search.kind.album.title, strings.library.chip.albums.title],
    ['artist', strings.search.kind.artist.title, strings.library.chip.artists.title],
    ['playlist', strings.search.kind.playlist.title, strings.favorites.group.playlists.title],
    ['other', strings.search.kind.other.title, strings.search.results.more.title],
  ] as const)('words the kind %s alone and in the plural', (kind, label, plural) => {
    expect(hitLine(hitOf({ kind, subtitle: null }))).toBe(label);
    expect(kindPlural(kind)).toBe(plural);
  });

  it('offers a See all label only for a kind with a filter', () => {
    expect(seeAllLabel('track')).toBe(strings.search.results.tracks.seeAll.label);
    expect(seeAllLabel('album')).toBe(strings.search.results.albums.seeAll.label);
    expect(seeAllLabel('artist')).toBe(strings.search.results.artists.seeAll.label);
    expect(seeAllLabel('playlist')).toBeNull();
    expect(seeAllLabel('other')).toBeNull();
  });

  it('says none were found in the words of each kind', () => {
    expect(noneFoundText('track')).toBe(strings.search.results.tracks.empty);
    expect(noneFoundText('album')).toBe(strings.search.results.albums.empty);
    expect(noneFoundText('artist')).toBe(strings.search.results.artists.empty);
  });

  it('labels a suggestion by its kind, and a query or unknown kind as a search', () => {
    expect(suggestionLabel('artist')).toBe(strings.search.kind.artist.title);
    expect(suggestionLabel('track')).toBe(strings.search.kind.track.title);
    expect(suggestionLabel('album')).toBe(strings.search.kind.album.title);
    expect(suggestionLabel('query')).toBe(strings.search.suggestion.query.title);
    expect(suggestionLabel('other')).toBe(strings.search.suggestion.query.title);
  });

  it.each([
    ['library_matches', strings.search.related.libraryMatches.title({ name: 'Dawn' })],
    ['album_tracks', strings.search.related.albumTracks.title({ name: 'Dawn' })],
    ['artist_albums', strings.search.related.artistAlbums.title({ name: 'Dawn' })],
    ['other', strings.search.related.other.title({ name: 'Dawn' })],
  ] as const)('titles a %s group with what it relates to', (relationship, title) => {
    expect(relatedTitle({ relationship, relatedTo: 'Dawn', items: [] })).toBe(title);
  });

  it('keys a row by kind, provider and id', () => {
    expect(hitKey(hitOf(), 0)).toBe('track-deezer-100');
    expect(hitKey(hitOf({ sources: [] }), THIRD_ROW)).toBe('track-none-First Light-2');
  });
});

describe('the label of a song in the playlist sheet', () => {
  it('names the song and its artist, or the song alone when it has no artist', () => {
    expect(playlistLabel('First Light', 'Ada Artist')).toBe('First Light — Ada Artist');
    expect(playlistLabel('First Light', null)).toBe('First Light');
    expect(playlistLabel('First Light', '')).toBe('First Light');
  });
});
