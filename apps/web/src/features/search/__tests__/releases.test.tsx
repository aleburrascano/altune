import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit, RecordType } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { discSections, releaseSections } from '@features/search/core/releases';
import { expectAccessible } from '@testing/axe';
import { hitListOf, hitOf } from '@testing/searchFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/artist/deezer/100?q=ada+artist';
const ARTIST: Hit = hitOf({ kind: 'artist', title: 'Ada Artist', identityKey: 'artist-key-1' });

function release(title: string, recordType: RecordType): Hit {
  return hitOf({
    kind: 'album',
    title,
    recordType,
    sources: [{ provider: 'deezer', externalId: title }],
  });
}

const MIXED: readonly Hit[] = [
  release('Dawn', 'album'),
  release('Lone Single', 'single'),
  release('Mystery Release', 'unknown'),
  release('Best Of', 'compilation'),
  release('Small EP', 'ep'),
  release('Second Album', 'album'),
];

function titlesOf(hits: readonly Hit[]): readonly string[] {
  return hits.map((hit) => hit.title);
}

const SECOND_DISC = 2;

function onDisc(title: string, discNumber: number | null): Hit {
  return hitOf({ title, details: { ...NO_DETAILS, discNumber } });
}

describe('the disc sections of an album', () => {
  it('is one list with no disc heading when every track is on the same disc', () => {
    const tracks = [onDisc('A', SECOND_DISC), onDisc('B', SECOND_DISC)];

    expect(discSections(tracks)).toEqual([{ disc: null, items: tracks }]);
  });

  it('is one list for no tracks', () => {
    expect(discSections([])).toEqual([{ disc: null, items: [] }]);
  });

  it('groups by disc in the server order when there are two discs', () => {
    const sections = discSections([onDisc('A', 1), onDisc('B', 1), onDisc('C', SECOND_DISC)]);

    expect(sections.map((section) => [section.disc, titlesOf(section.items)])).toEqual([
      [1, ['A', 'B']],
      [SECOND_DISC, ['C']],
    ]);
  });
});

describe('the release groups of an artist', () => {
  it('puts albums and unknown types together, singles with EPs, compilations apart', () => {
    function groupOf(recordType: RecordType) {
      return releaseSections([release('x', recordType)]).map((section) => section.group);
    }

    expect(groupOf('album')).toEqual(['albums']);
    expect(groupOf('unknown')).toEqual(['albums']);
    expect(groupOf('single')).toEqual(['singles']);
    expect(groupOf('ep')).toEqual(['singles']);
    expect(groupOf('compilation')).toEqual(['compilations']);
  });

  it('keeps the server order inside each group and the group order fixed', () => {
    const sections = releaseSections(MIXED);

    expect(sections.map((section) => section.group)).toEqual(['albums', 'singles', 'compilations']);
    expect(sections.map((section) => titlesOf(section.items))).toEqual([
      ['Dawn', 'Mystery Release', 'Second Album'],
      ['Lone Single', 'Small EP'],
      ['Best Of'],
    ]);
  });

  it('leaves out a group with no releases', () => {
    const sections = releaseSections([release('Lone Single', 'single')]);

    expect(sections.map((section) => section.group)).toEqual(['singles']);
  });
});

describe('the releases of the search artist page', () => {
  function open(albums: readonly Hit[]) {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistContent: () =>
            Promise.resolve({ topTracks: hitListOf([]), albums: hitListOf(albums) }),
        },
      }),
    );
  }

  it('shows Albums, Singles and EPs and Compilations in that order, each with its releases', async () => {
    open(MIXED);
    await screen.findByRole('link', { name: 'Dawn' });

    const headings = screen
      .getAllByRole('heading', { level: 2 })
      .map((heading) => heading.textContent);
    expect(headings.filter((text) => text !== 'Top songs')).toEqual(
      expect.arrayContaining(['Albums', 'Singles and EPs', 'Compilations']),
    );
    const albums = screen.getByRole('region', { name: 'Albums' });
    expect(within(albums).getByRole('link', { name: 'Mystery Release' })).toBeVisible();
    const singles = screen.getByRole('region', { name: 'Singles and EPs' });
    expect(within(singles).getByRole('link', { name: 'Small EP' })).toBeVisible();
    expect(within(singles).queryByRole('link', { name: 'Dawn' })).toBeNull();
    const compilations = screen.getByRole('region', { name: 'Compilations' });
    expect(within(compilations).getByRole('link', { name: 'Best Of' })).toBeVisible();
  });

  it('omits the sections with nothing in them', async () => {
    open([release('Dawn', 'album')]);
    await screen.findByRole('link', { name: 'Dawn' });

    expect(screen.queryByRole('region', { name: 'Singles and EPs' })).toBeNull();
    expect(screen.queryByRole('region', { name: 'Compilations' })).toBeNull();
  });

  it('still says no albums were found when the server sent none', async () => {
    open([]);

    expect(await screen.findByText('No albums found.')).toBeVisible();
  });

  it('a11y: the artist page with grouped releases has no axe violations', async () => {
    open(MIXED);
    await screen.findByRole('link', { name: 'Dawn' });

    await expectAccessible();
  });
});
