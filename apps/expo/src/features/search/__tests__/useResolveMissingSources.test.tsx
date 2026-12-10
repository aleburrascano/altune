import { renderHook, waitFor } from '@testing-library/react-native';
import { partialOf } from '@testing/typedDoubles';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';

import { useResolveMissingSources } from '@features/search/view/useResolveMissingSources';
import { createMemoryDetailPort } from '@testing/fakes/search/inMemory/detailPort';
import type { DetailPort } from '@features/search/ports/detailPorts';
import type { DetailWarning, RecordingDetailPort } from '@testing/fakes/search/inMemory/detailPort';
import { createPortWrapper, createTestQueryClient } from '@testing/queryHarness';

function track(overrides: Partial<DiscoveryResult> = {}): DiscoveryResult {
  const defaults = discoveryResultFactory.build({
    kind: 'track',
    title: 'Karma Police',
    subtitle: 'Radiohead',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: {},
  });
  return { ...defaults, ...overrides };
}

const source = partialOf<DiscoveryResult['sources'][number]>({
  provider: 'youtube',
  external_id: 'abc',
});

const otherSource = partialOf<DiscoveryResult['sources'][number]>({
  provider: 'deezer',
  external_id: 'other',
});

function album(title: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title,
    subtitle: 'Fleetwood Mac',
    sources: [],
    extras: {},
  });
}

interface Search {
  q: string;
  kinds: readonly string[] | undefined;
}
type Searches = Search[];
interface CountingPort {
  port: DetailPort;
  searches: Searches;
  warnings: DetailWarning[];
}

function countingPort(port: RecordingDetailPort): CountingPort {
  const searches: Searches = [];
  return {
    searches,
    warnings: port.warnings,
    port: {
      ...port,
      searchDiscovery: (params, signal) => {
        searches.push({ q: params.q, kinds: params.kinds });
        return port.searchDiscovery(params, signal);
      },
    },
  };
}

function seeded(discovery: DiscoveryResult[]) {
  return countingPort(createMemoryDetailPort({ discovery }));
}

function failing(message: string) {
  return countingPort({
    ...createMemoryDetailPort(),
    searchDiscovery: () => Promise.reject(new Error(message)),
  });
}

function wrapperFor(port: DetailPort) {
  return createPortWrapper(createTestQueryClient(), { detail: port });
}

describe('useResolveMissingSources', () => {
  it('returns the result untouched without querying when it already has sources', () => {
    const { port, searches } = seeded([]);
    const input = track({ sources: [source] });
    const { result } = renderHook(() => useResolveMissingSources(input), {
      wrapper: wrapperFor(port),
    });

    expect(result.current).toEqual({ resolved: input, isResolving: false });
    expect(searches).toEqual([]);
  });

  it('searches for the title and artist of the kind it is resolving', async () => {
    const { port, searches } = seeded([]);
    const { result } = renderHook(() => useResolveMissingSources(track()), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() => expect(result.current.isResolving).toBe(false));
    expect(searches).toEqual([{ q: 'Karma Police Radiohead', kinds: ['track'] }]);
  });

  it('backfills sources from the candidate with the same server identity key, keeping its own extras on top', async () => {
    const { port } = seeded([
      track({
        title: 'Karma Police',
        subtitle: 'Someone Else',
        identity_key: 'karma police|someone else',
        sources: [source],
      }),
      track({
        title: ' karma police ',
        subtitle: 'RADIOHEAD',
        identity_key: 'karma police|radiohead',
        sources: [source],
        extras: { a: 1, b: 1 },
      }),
    ]);
    const input = track({ extras: { b: 2 } });
    const { result } = renderHook(() => useResolveMissingSources(input), {
      wrapper: wrapperFor(port),
    });

    expect(result.current.isResolving).toBe(true);
    await waitFor(() => expect(result.current.resolved.sources).toEqual([source]));
    expect(result.current.resolved.extras).toEqual({ a: 1, b: 2 });
    expect(result.current.isResolving).toBe(false);
  });

  it('takes the photo of the match when the result has none, and keeps its own otherwise', async () => {
    const { port } = seeded([track({ sources: [source], image_url: 'https://img/match.jpg' })]);
    const { result: bare } = renderHook(() => useResolveMissingSources(track()), {
      wrapper: wrapperFor(port),
    });
    const { result: pictured } = renderHook(
      () => useResolveMissingSources(track({ image_url: 'https://img/own.jpg' })),
      { wrapper: wrapperFor(port) },
    );

    await waitFor(() => expect(bare.current.resolved.image_url).toBe('https://img/match.jpg'));
    await waitFor(() => expect(pictured.current.resolved.sources).toEqual([source]));
    expect(pictured.current.resolved.image_url).toBe('https://img/own.jpg');
  });

  it('keeps the original result when no candidate matches', async () => {
    const { port } = seeded([
      track({
        title: 'Paranoid Android',
        identity_key: 'paranoid android|radiohead',
        sources: [source],
      }),
    ]);
    const input = track();
    const { result } = renderHook(() => useResolveMissingSources(input), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() => expect(result.current.isResolving).toBe(false));
    expect(result.current.resolved).toBe(input);
  });

  it('matches an album by the identity key the server sent, not by its stored name', async () => {
    const { port } = seeded([
      { ...album('Tusk'), sources: [otherSource] },
      { ...album('Rumours'), sources: [source] },
    ]);
    const { result } = renderHook(() => useResolveMissingSources(album('RUMOURS')), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() => expect(result.current.resolved.sources).toEqual([source]));
  });

  it('stays silent when the query succeeds with no match', async () => {
    const { port, warnings } = seeded([]);
    const { result } = renderHook(() => useResolveMissingSources(track()), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() => expect(result.current.isResolving).toBe(false));
    expect(warnings).toEqual([]);
  });

  it('stops resolving once a failed query settles', async () => {
    const { port } = failing('network down');
    const input = track();
    const { result } = renderHook(() => useResolveMissingSources(input), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() => expect(result.current.isResolving).toBe(false));
    expect(result.current.resolved).toBe(input);
  });

  it('logs the kind, title and artist it was resolving when the query fails', async () => {
    const { port, warnings } = failing('network down');
    renderHook(() => useResolveMissingSources(track()), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() =>
      expect(warnings).toContainEqual([
        '[detail] source resolution fetch failed',
        { kind: 'track', title: 'Karma Police', subtitle: 'Radiohead', error: 'network down' },
      ]),
    );
  });
});
