import { describe, expect, it } from 'vitest';
import {
  defaultSortOf,
  paramsOf,
  searchOf,
  searchableText,
  sortOptionsOf,
} from '@features/library/core/libraryView';

function paramsFrom(text: string) {
  return paramsOf(new URLSearchParams(text));
}

describe('the library address', () => {
  it('opens on playlists, most recent first, with no search', () => {
    expect(paramsFrom('')).toEqual({ chip: 'playlists', sort: 'recent', q: '' });
  });

  it('reads the section, the sort and the search from the address', () => {
    expect(paramsFrom('view=tracks&sort=year&q=light')).toEqual({
      chip: 'tracks',
      sort: 'year',
      q: 'light',
    });
  });

  it('falls back to the default for a section it does not know', () => {
    expect(paramsFrom('view=podcasts').chip).toBe('playlists');
  });

  it('falls back to the section default for a sort the section does not offer', () => {
    expect(paramsFrom('view=artists&sort=year').sort).toBe('az');
    expect(paramsFrom('view=playlists&sort=year').sort).toBe('recent');
    expect(paramsFrom('view=tracks&sort=loudest').sort).toBe('recent');
  });

  it('opens albums and artists A to Z, and tracks and playlists most recent first', () => {
    expect(defaultSortOf('albums')).toBe('az');
    expect(defaultSortOf('artists')).toBe('az');
    expect(defaultSortOf('tracks')).toBe('recent');
    expect(defaultSortOf('playlists')).toBe('recent');
  });

  it('offers a year sort only where the server has one', () => {
    expect(sortOptionsOf('albums').map((option) => option.sort)).toEqual(['recent', 'az', 'year']);
    expect(sortOptionsOf('artists').map((option) => option.sort)).toEqual(['recent', 'az']);
    expect(sortOptionsOf('playlists').map((option) => option.sort)).toEqual(['recent', 'az']);
  });

  it('drops a search the server would not take: too short, or only spaces', () => {
    expect(searchableText(' a ')).toBe('');
    expect(searchableText('   ')).toBe('');
    expect(searchableText('  ab ')).toBe('ab');
  });

  it('writes only what differs from the defaults', () => {
    expect(searchOf({ chip: 'playlists', sort: 'recent', q: '' }).toString()).toBe('');
    expect(searchOf({ chip: 'albums', sort: 'az', q: '' }).toString()).toBe('view=albums');
    expect(searchOf({ chip: 'tracks', sort: 'az', q: 'dawn' }).toString()).toBe(
      'view=tracks&sort=az&q=dawn',
    );
  });
});
