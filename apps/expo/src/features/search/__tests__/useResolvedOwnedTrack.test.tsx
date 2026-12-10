import { TestDetailProvider } from '@testing/fakes/search/TestDetailProvider';
import { asTrackId } from '@shared/catalog';
import { fixtureIdentityKey } from '@testing/factories';
import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { renderHook } from '@testing-library/react-native';

import { ownedTrack } from '@features/search/core/ownedTrack';
import { useResolvedOwnedTrack } from '@features/search/view/useOwnedTrack';
import type { OwnedTrack } from '@features/search/core/ownedTrack';
import { createAppTelemetry } from '@shared/telemetry';
import { sendTestTelemetry } from '@testing/test/api';
import {
  replaceTestTelemetry,
  testDevice,
  testLifecycle,
  testTelemetry,
} from '@testing/test/services';
import { testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { memoryOutboxStore } from '@testing/fakes/telemetry/memoryOutbox';
import { signInAsA } from '@features/search/__tests__/switchableSession';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

beforeEach(() => {
  recordLogs();
});

const SAVED_ID = asTrackId('saved-1');
const IDENTITY_KEY = fixtureIdentityKey('Idioteque', 'Radiohead');

function resolve(stamped: OwnedTrack | null, identityKey?: string): OwnedTrack | null {
  return renderHook(() => useResolvedOwnedTrack(stamped, identityKey), {
    wrapper: TestDetailProvider,
  }).result.current;
}

beforeEach(() => {
  testAcquisition.trackStatus.getState().reset();
});

afterEach(() => {
  testAcquisition.trackStatus.getState().reset();
});

describe('useResolvedOwnedTrack', () => {
  it('finds a track saved under the same identity key when the row carries no id', () => {
    testAcquisition.trackStatus.getState().link(IDENTITY_KEY, SAVED_ID);
    testAcquisition.trackStatus
      .getState()
      .patch(SAVED_ID, { acquisitionStatus: 'pending', failureMessage: null });

    expect(resolve(null, IDENTITY_KEY)).toEqual({
      trackId: SAVED_ID,
      acquisitionStatus: 'pending',
    });
  });

  it('finds nothing for a row whose identity key differs from the saved track', () => {
    testAcquisition.trackStatus.getState().link(IDENTITY_KEY, SAVED_ID);

    expect(resolve(null, 'other|radiohead')).toBeNull();
  });

  it('finds nothing when the row has neither a stamped track nor an identity', () => {
    testAcquisition.trackStatus.getState().link(IDENTITY_KEY, SAVED_ID);

    expect(resolve(null)).toBeNull();
  });

  it('keeps the stamped track when no identity is given and nothing is live', () => {
    const stamped = ownedTrack(SAVED_ID, 'ready', null);

    expect(resolve(stamped)).toBe(stamped);
  });

  it('keeps a live failure the retry would not fix as not retryable', () => {
    testAcquisition.trackStatus.getState().patch(SAVED_ID, {
      acquisitionStatus: 'failed',
      failureMessage: 'duplicate',
      retryable: false,
    });

    expect(resolve(ownedTrack(SAVED_ID, 'pending', null))).toEqual({
      trackId: SAVED_ID,
      acquisitionStatus: 'failed',
      failureMessage: 'duplicate',
      retryable: false,
    });
  });

  it('treats a live failure with no retry hint as retryable', () => {
    testAcquisition.trackStatus
      .getState()
      .patch(SAVED_ID, { acquisitionStatus: 'failed', failureMessage: 'timeout' });

    expect(resolve(ownedTrack(SAVED_ID, 'pending', null))).toEqual({
      trackId: SAVED_ID,
      acquisitionStatus: 'failed',
      failureMessage: 'timeout',
      retryable: true,
    });
  });
});

describe('cross-account acquisition-status leak on a shared device', () => {
  beforeEach(() => {
    replaceTestTelemetry(
      createAppTelemetry({
        store: memoryOutboxStore(),
        send: sendTestTelemetry,
        session: testLifecycle,
        appState: testAppState,
        appVersion: testDevice.appVersion,
      }),
    );
    testTelemetry.followSignedInUser();
  });

  it('after A saves a track and B signs in, useOwnedTrack no longer resolves A save status for a shared identity', async () => {
    const account = await signInAsA();
    testAcquisition.trackStatus
      .getState()
      .patch(SAVED_ID, { acquisitionStatus: 'ready', failureMessage: null });
    testAcquisition.trackStatus.getState().link(IDENTITY_KEY, SAVED_ID);

    const owned = renderHook(() => useResolvedOwnedTrack(null, IDENTITY_KEY), {
      wrapper: TestDetailProvider,
    });
    expect(owned.result.current).toEqual({ trackId: SAVED_ID, acquisitionStatus: 'ready' });

    account.switchToB();

    expect(owned.result.current).toBeNull();
    expect(testAcquisition.trackStatus.getState().statuses).toEqual({});
    expect(testAcquisition.trackStatus.getState().identities).toEqual({});

    account.unmount();
  });
});
