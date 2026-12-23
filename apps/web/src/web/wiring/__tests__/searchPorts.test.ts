import { createApiClient } from '@shared/apiClient';
import { fakeDownloadsService } from '@testing/downloadFakes';
import { fakePlayer } from '@testing/fakePlayer';
import { scriptedFetch } from '@testing/scriptedFetch';
import { describe, expect, it } from 'vitest';
import { createSearchPorts } from '@/web/wiring/searchPorts';

const HALF = 0.5;

function ports() {
  const client = createApiClient(
    { baseUrl: 'https://api.example.com' },
    {
      fetch: scriptedFetch([]).fetch,
      accessToken: () => Promise.resolve('tok'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return createSearchPorts(client, fakePlayer(), fakeDownloadsService());
}

describe('the search ports the app wires', () => {
  it('makes a new event id each time it is asked', () => {
    const { newEventId } = ports();

    expect(newEventId()).not.toBe(newEventId());
  });

  it('watches nothing, and fails nothing, where the browser cannot watch visibility', () => {
    const seen: number[] = [];
    const watch = ports().watchVisibility((entries) => {
      seen.push(entries.length);
    }, HALF);

    watch.disconnect();

    expect(globalThis.IntersectionObserver).toBeUndefined();
    expect(seen).toEqual([]);
  });
});
