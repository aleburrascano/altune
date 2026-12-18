import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import { NO_DETAILS } from '@features/search/core/hit';
import { hitOf, pageOf } from '@testing/searchFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/search?q=dawn';
const TOTAL = 57;
const RELATED_COUNT = 3;
const RELATED_HEADING = /^Related to/;
const DEEZER_NOTE = /Deezer/;
const TRACK = hitOf({ title: 'Dawn Song', favoriteKey: 'fav-track' });
const LIBRARY_TRACK = hitOf({
  title: 'Dawn In Library',
  favoriteKey: 'fav-lib',
  sources: [{ provider: 'deezer', externalId: '11' }],
});

function pageWith(overrides: Parameters<typeof pageOf>[0]) {
  return pageOf({
    results: [TRACK],
    sections: [{ kind: 'track', hasMore: false, items: [TRACK] }],
    ...overrides,
  });
}

function renderPage(overrides: Parameters<typeof pageOf>[0]) {
  return renderSearch(portsWith({ search: () => Promise.resolve(pageWith(overrides)) }), PATH);
}

describe('the results page shows what the server sent about the search', () => {
  it('shows the result count the server sent, not the number loaded', async () => {
    renderPage({ total: TOTAL });

    expect(await screen.findByText('57 results')).toBeVisible();
  });

  it('keeps the count to the one the server sent when it says the list is incomplete', async () => {
    renderPage({ total: TOTAL, partial: true });

    expect(await screen.findByText('57 results. Some results may be missing')).toBeInTheDocument();
  });

  it('shows each related group under its own heading, in the server order, and leaves out an empty one', async () => {
    renderPage({
      related: [
        { relationship: 'library_matches', relatedTo: 'dawn', items: [LIBRARY_TRACK] },
        { relationship: 'album_tracks', relatedTo: 'Dawn', items: [hitOf({ title: 'Opening' })] },
        { relationship: 'artist_albums', relatedTo: 'Ada', items: [] },
        { relationship: 'other', relatedTo: 'Ada', items: [hitOf({ title: 'Mystery' })] },
      ],
    });

    const library = await screen.findByRole('region', { name: 'In your library, matching dawn' });
    expect(within(library).getByRole('link', { name: 'Dawn In Library' })).toBeVisible();
    const tracks = screen.getByRole('region', { name: 'Songs on Dawn' });
    expect(within(tracks).getByRole('link', { name: 'Opening' })).toBeVisible();
    expect(screen.queryByRole('region', { name: 'Albums by Ada' })).not.toBeInTheDocument();
    expect(
      within(screen.getByRole('region', { name: 'Related to Ada' })).getByRole('link', {
        name: 'Mystery',
      }),
    ).toBeVisible();
    const order = screen
      .getAllByRole('region')
      .map((region) => region.getAttribute('aria-label'))
      .filter((label) => label !== null && label !== 'Songs' && label !== 'Unreleased');
    expect(order.slice(order.length - RELATED_COUNT)).toEqual([
      'In your library, matching dawn',
      'Songs on Dawn',
      'Related to Ada',
    ]);
  });

  it('shows no related heading when the server sent no groups', async () => {
    renderPage({});

    await screen.findByRole('link', { name: 'Dawn Song' });
    expect(screen.queryByRole('region', { name: RELATED_HEADING })).not.toBeInTheDocument();
  });

  it('says which source did not answer, and how', async () => {
    renderPage({
      partial: true,
      providers: [
        { provider: 'deezer', status: 'ok' },
        { provider: 'itunes', status: 'timeout' },
        { provider: 'spotify', status: 'rate_limited' },
        { provider: 'soundcloud', status: 'circuit_open' },
        { provider: 'qobuz', status: 'error' },
        { provider: 'youtube', status: 'pending' },
        { provider: 'genius', status: 'unknown' },
      ],
    });

    const note = await screen.findByRole('note');
    expect(within(note).getByText('iTunes did not answer in time.')).toBeVisible();
    expect(within(note).getByText('Spotify is busy right now.')).toBeVisible();
    expect(within(note).getByText('SoundCloud is paused after repeated errors.')).toBeVisible();
    expect(within(note).getByText('qobuz had an error.')).toBeVisible();
    expect(within(note).getByText('YouTube is still loading.')).toBeVisible();
    expect(within(note).getByText('Genius did not answer well.')).toBeVisible();
    expect(within(note).queryByText(DEEZER_NOTE)).not.toBeInTheDocument();
  });

  it('shows no source note when every source answered', async () => {
    renderPage({ providers: [{ provider: 'deezer', status: 'ok' }] });

    await screen.findByRole('link', { name: 'Dawn Song' });
    expect(screen.queryByRole('note')).not.toBeInTheDocument();
  });
});

describe('a result row shows what the server sent about the result', () => {
  it('marks a result that is already in the library and one that has lyrics', async () => {
    const marked = hitOf({ title: 'Marked', inLibrary: true, hasLyrics: true });
    renderPage({
      results: [marked],
      sections: [{ kind: 'track', hasMore: false, items: [marked] }],
    });

    const row = (await screen.findByRole('link', { name: 'Marked' })).closest('li');
    expect(within(row ?? document.body).getByText('In your library')).toBeVisible();
    expect(within(row ?? document.body).getByText('Lyrics')).toBeVisible();
  });

  it('marks nothing on a result that has neither', async () => {
    renderPage({});

    await screen.findByRole('link', { name: 'Dawn Song' });
    expect(screen.queryByText('Lyrics')).not.toBeInTheDocument();
    expect(screen.queryByText('In your library')).not.toBeInTheDocument();
  });

  it('tells two artists with one name apart and says how many more the server folded in', async () => {
    const artist = hitOf({
      kind: 'artist',
      title: 'Ada',
      subtitle: null,
      collapsedArtists: 3,
      sources: [{ provider: 'deezer', externalId: '300' }],
      details: { ...NO_DETAILS, disambiguation: 'the band from Leeds' },
    });
    renderPage({
      results: [artist],
      topResult: null,
      sections: [{ kind: 'artist', hasMore: false, items: [artist] }],
    });

    expect(await screen.findByText('and 3 more with this name')).toBeVisible();
    expect(screen.getByRole('link', { name: 'Ada' })).toBeVisible();
  });

  it('describes an album with its release kind detail and its guests by role', async () => {
    const album = hitOf({
      kind: 'album',
      title: 'Dawn Live',
      year: 2019,
      details: { ...NO_DETAILS, secondaryTypes: 'live, remix' },
    });
    const song = hitOf({
      title: 'Duet',
      featuredArtists: [{ name: 'Bo', role: 'featured' }],
    });
    renderPage({
      results: [album, song],
      sections: [{ kind: 'track', hasMore: false, items: [song, album] }],
    });

    expect(await screen.findByText('Album · Ada Artist · 2019 · live, remix')).toBeVisible();
    expect(screen.getByText('Song · Ada Artist feat. Bo')).toBeVisible();
  });
});
