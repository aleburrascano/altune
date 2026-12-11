import { resolveHitOptions } from '@features/search/core/queries';
import { QueryClient } from '@tanstack/react-query';
import { fakeSearchPorts, hitOf, pageOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const SAME_QUERY = 'first light ada artist';

describe('resolveHitOptions', () => {
  it('keeps two results with the same title and artist apart', async () => {
    const first = hitOf({ sources: [{ provider: 'deezer', externalId: '1' }] });
    const second = hitOf({ sources: [{ provider: 'deezer', externalId: '2' }] });
    const ports = fakeSearchPorts();
    const search = {
      ...ports.search,
      search: () => Promise.resolve(pageOf({ results: [first, second] })),
    };
    const client = new QueryClient();

    const one = await client.fetchQuery(
      resolveHitOptions(search, 'track', { provider: 'deezer', externalId: '1' }, SAME_QUERY),
    );
    const two = await client.fetchQuery(
      resolveHitOptions(search, 'track', { provider: 'deezer', externalId: '2' }, SAME_QUERY),
    );

    expect(one?.sources[0]?.externalId).toBe('1');
    expect(two?.sources[0]?.externalId).toBe('2');
  });
});
