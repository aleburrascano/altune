import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import { ApiError } from '@shared/failure';
import { hitOf, pageOf } from '@testing/searchFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

const PATH = '/search?q=first+light';
const SERVER_ERROR = 503;
const TRACK = hitOf({
  resultSignature: 'sig-1',
  confidence: 'high',
  sources: [{ provider: 'deezer', externalId: '100' }],
});
const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  favoriteKey: 'fav-album',
  resultSignature: 'sig-2',
  confidence: 'low',
  sources: [{ provider: 'itunes', externalId: '200' }],
});

function page(overrides: Parameters<typeof pageOf>[0] = {}) {
  return pageOf({
    searchId: 'search-1',
    results: [TRACK, ALBUM],
    sections: [
      { kind: 'track', hasMore: false, items: [TRACK] },
      { kind: 'album', hasMore: false, items: [ALBUM] },
    ],
    ...overrides,
  });
}

describe('discovery events from the search screen', () => {
  it('sends result_picked and result_clicked with the position in the whole list, not in the section, and carries the search id in the link', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith({ search: () => Promise.resolve(page()) }),
      PATH,
      telemetry,
    );
    const link = await screen.findByRole('link', { name: 'Dawn' });

    expect(link).toHaveAttribute('href', expect.stringContaining('sid=search-1'));
    await user.click(link);

    expect(events).toContainEqual({
      type: 'result_picked',
      search_id: 'search-1',
      payload: {
        position: 1,
        kind: 'album',
        was_top_result: false,
        via: 'click',
        result_signature: 'sig-2',
      },
    });

    expect(events).toContainEqual({
      type: 'result_clicked',
      search_id: 'search-1',
      payload: {
        kind: 'album',
        confidence: 'low',
        provider: 'itunes',
        external_id: '200',
        result_signature: 'sig-2',
        position: 1,
      },
    });
  });

  it('sends library_add with the search id once a save is accepted, and nothing when it is refused', async () => {
    const { telemetry, events } = recordingTelemetry();
    let accept = false;
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(page()) },
        {
          library: {
            addTrack: () =>
              accept
                ? Promise.resolve({ id: 't-1', status: 'pending' })
                : Promise.reject(new Error('down')),
            retryDownload: () => Promise.resolve(),
          },
        },
      ),
      PATH,
      telemetry,
    );
    const save = await screen.findByRole('button', { name: 'Save First Light to your library' });

    await user.click(save);
    await screen.findByRole('alert');
    expect(events.filter((event) => event.type === 'library_add')).toEqual([]);

    accept = true;
    await user.click(screen.getByRole('button', { name: 'Save First Light to your library' }));

    await vi.waitFor(() => {
      expect(events).toContainEqual({
        type: 'library_add',
        search_id: 'search-1',
        payload: {
          provider: 'deezer',
          external_id: '100',
          year: null,
          result_signature: 'sig-1',
        },
      });
    });
  });

  it('sends search_degraded once when a source did not answer, listing only that source', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderSearch(
      portsWith({
        search: () =>
          Promise.resolve(
            page({
              partial: true,
              providers: [
                { provider: 'deezer', status: 'ok' },
                { provider: 'qobuz', status: 'timeout' },
              ],
            }),
          ),
      }),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });

    const degraded = events.filter((event) => event.type === 'search_degraded');
    expect(degraded).toEqual([
      {
        type: 'search_degraded',
        search_id: 'search-1',
        payload: {
          result_count: 2,
          degraded_providers: [{ provider: 'qobuz', status: 'timeout' }],
        },
      },
    ]);
  });

  it('sends nothing about degradation when every source answered', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderSearch(portsWith({ search: () => Promise.resolve(page()) }), PATH, telemetry);
    await screen.findByRole('heading', { name: 'Songs' });

    expect(events.filter((event) => event.type === 'search_degraded')).toEqual([]);
  });

  it('sends search_failed with the status and correlation id when the search is refused', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderSearch(
      portsWith({
        search: () => Promise.reject(new ApiError(SERVER_ERROR, 'down', undefined, 'c0ffee01')),
      }),
      PATH,
      telemetry,
    );
    await screen.findByRole('alert');

    expect(events).toContainEqual({
      type: 'search_failed',
      payload: { source: 'search', status: SERVER_ERROR, correlation_id: 'c0ffee01' },
    });
  });
});
