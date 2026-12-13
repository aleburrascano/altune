import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import { hitOf, pageOf } from '@testing/searchFakes';
import type { FakeIntersection } from '@testing/telemetryFakes';
import { installFakeIntersection, recordingTelemetry } from '@testing/telemetryFakes';
import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

const PATH = '/search?q=first+light';
const HALF = 0.5;
const JUST_UNDER_HALF = 0.49;
const TRACK = hitOf({
  resultSignature: 'sig-1',
  confidence: 'high',
  sources: [{ provider: 'deezer', externalId: '100' }],
});
const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  favoriteKey: 'fav-album',
  resultSignature: 'sig-2',
  confidence: 'low',
  sources: [{ provider: 'itunes', externalId: '200' }],
});

function page(searchId: string | null) {
  return pageOf({
    searchId,
    results: [TRACK, ALBUM],
    sections: [
      { kind: 'track', hasMore: false, items: [TRACK] },
      { kind: 'album', hasMore: false, items: [ALBUM] },
    ],
  });
}

let intersection: FakeIntersection | null = null;

afterEach(() => {
  intersection?.restore();
  intersection = null;
});

describe('search impressions', () => {
  it('sends one results_shown with a row per result once half of a result is in view', async () => {
    intersection = installFakeIntersection();
    const { telemetry, events } = recordingTelemetry();
    renderSearch(portsWith({ search: () => Promise.resolve(page('search-1')) }), PATH, telemetry);
    await screen.findByRole('heading', { name: 'Songs' });

    act(() => {
      intersection?.reveal(HALF);
    });
    act(() => {
      intersection?.reveal(HALF);
    });

    expect(events).toEqual([
      {
        type: 'results_shown',
        search_id: 'search-1',
        correlation_id: 'journey-1',
        payload: {
          results: [
            { result_signature: 'sig-1', position: 0, provider: 'deezer', confidence: 'high' },
            { result_signature: 'sig-2', position: 1, provider: 'itunes', confidence: 'low' },
          ],
        },
      },
    ]);
  });

  it('sends nothing while less than half of every result is in view', async () => {
    intersection = installFakeIntersection();
    const { telemetry, events } = recordingTelemetry();
    renderSearch(portsWith({ search: () => Promise.resolve(page('search-1')) }), PATH, telemetry);
    await screen.findByRole('heading', { name: 'Songs' });

    act(() => {
      intersection?.reveal(JUST_UNDER_HALF);
    });

    expect(events).toEqual([]);
  });

  it('watches only the search results, not the unreleased rows', async () => {
    intersection = installFakeIntersection();
    const { telemetry } = recordingTelemetry();
    renderSearch(portsWith({ search: () => Promise.resolve(page('search-1')) }), PATH, telemetry);
    await screen.findByRole('heading', { name: 'Songs' });

    expect(intersection.observed().every((row) => row.matches('.sx-top, li.hit, li.sx-card'))).toBe(
      true,
    );
    expect(intersection.observed().length).toBeGreaterThan(0);
  });

  it('sends nothing for a reply without a search id', async () => {
    intersection = installFakeIntersection();
    const { telemetry, events } = recordingTelemetry();
    renderSearch(portsWith({ search: () => Promise.resolve(page(null)) }), PATH, telemetry);
    await screen.findByRole('heading', { name: 'Songs' });

    act(() => {
      intersection?.reveal(1);
    });

    expect(events).toEqual([]);
  });

  it('shows the results and sends nothing where the browser cannot watch visibility', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderSearch(portsWith({ search: () => Promise.resolve(page('search-1')) }), PATH, telemetry);

    expect(await screen.findByRole('heading', { name: 'Songs' })).toBeInTheDocument();
    expect(events).toEqual([]);
  });
});
