import { renderHook } from '@testing-library/react-native';
import { fakeOf, pushedHref } from '@testing/typedDoubles';
import type { ImperativeRouter } from 'expo-router';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import {
  readDetailHandoff,
  runSignOutCleanups,
  testDetailHandoffs,
  TestServices,
} from '@testing/test/services';

import { detailRouteFor, featuringHref, openDetail } from '@features/search/core/detailNavigation';
import { useOpenDetail, useOpenFeaturing } from '@features/search/view/detail/useNavigation';
import {
  navigatorWrapper,
  recordingNavigator,
} from '@features/search/__tests__/recordingNavigator';

function track(title: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title,
    subtitle: 'Artist',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: {},
  });
}

beforeEach(() => {
  runSignOutCleanups();
});

describe('detailRouteFor', () => {
  it('builds the detail route under the given tab root', () => {
    expect(detailRouteFor('library')).toBe('/library/detail');
    expect(detailRouteFor('discover')).toBe('/discover/detail');
  });
});

describe('featuringRouteFor', () => {
  it('builds the featuring route matching the library detail route', () => {
    expect(
      featuringHref('/library/detail', { name: 'Kid', mbid: null, deezer_id: null }),
    ).toMatchObject({ pathname: '/library/featuring' });
  });

  it('builds the featuring route matching the discover detail route', () => {
    expect(
      featuringHref('/discover/detail', { name: 'Kid', mbid: null, deezer_id: null }),
    ).toMatchObject({ pathname: '/discover/featuring' });
  });
});

describe('openDetail', () => {
  it('pushes the given route carrying the result, resolvable from the handoff', () => {
    const push = jest.fn();
    const router = fakeOf<ImperativeRouter>({ push });
    const result = track('Midnight City');

    openDetail(router, testDetailHandoffs, '/discover/detail', result);

    expect(push).toHaveBeenCalledTimes(1);
    const href = pushedHref(push);
    expect(href.pathname).toBe('/discover/detail');
    expect(readDetailHandoff(href.params.handoff)?.tapped).toEqual(result);
  });
});

describe('useOpenDetail', () => {
  it('pushes the same href openDetail does', () => {
    const navigator = recordingNavigator();
    const { push } = navigator;
    const result = track('Midnight City');

    const { result: hook } = renderHook(() => useOpenDetail('/library/detail'), {
      wrapper: navigatorWrapper(navigator, TestServices),
    });
    hook.current(result);

    expect(push).toHaveBeenCalledTimes(1);
    const href = pushedHref(push);
    expect(href.pathname).toBe('/library/detail');
    expect(readDetailHandoff(href.params.handoff)?.tapped).toEqual(result);
  });
});

describe('featuringHref', () => {
  it('carries only the name when the artist has no ids', () => {
    expect(featuringHref('/discover/detail', { name: 'Kid', mbid: null, deezer_id: null })).toEqual(
      {
        pathname: '/discover/featuring',
        params: { name: 'Kid' },
      },
    );
  });

  it('adds mbid and stringified deezer_id when present', () => {
    expect(featuringHref('/library/detail', { name: 'Kid', mbid: 'mb-1', deezer_id: 42 })).toEqual({
      pathname: '/library/featuring',
      params: { name: 'Kid', mbid: 'mb-1', deezer_id: '42' },
    });
  });
});

describe('useOpenFeaturing', () => {
  it('pushes the same href featuringHref builds', () => {
    const navigator = recordingNavigator();
    const { push } = navigator;
    const artist = { name: 'Kid', mbid: 'mb-1', deezer_id: 42 };

    const { result: hook } = renderHook(() => useOpenFeaturing('/library/detail'), {
      wrapper: navigatorWrapper(navigator),
    });
    hook.current(artist);

    expect(push).toHaveBeenCalledWith(featuringHref('/library/detail', artist));
  });
});
