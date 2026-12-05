import { TestDetailProvider } from '@testing/fakes/search/TestDetailProvider';
import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { stateOf, styleOf } from '@testing/nodeProps';
import React from 'react';
import { Text } from 'react-native';

import { fireEvent, render, screen, waitFor, act, within } from '@testing-library/react-native';
import { asTrackId, type CreateTrackRequest, type DiscoveryResult } from '@shared/catalog';
import {
  discoveryResultFactory,
  fixtureIdentityKey,
  trackResponseFactory,
} from '@testing/factories';
import type { OwnedTrack } from '@features/search/core/ownedTrack';
import { SaveAllPill, TrackSaveControl, TrackSavePill } from '@features/search/view/SaveControls';
import { createAppTelemetry } from '@shared/telemetry';
import { sendTestTelemetry } from '@testing/testApi';
import {
  replaceTestTelemetry,
  testDevice,
  testLifecycle,
  testTelemetry,
} from '@testing/testServices';
import { testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { memoryOutboxStore } from '@testing/fakes/telemetry/memoryOutbox';
import { signInAsA } from '@features/search/__tests__/switchableSession';
import {
  useOwnedPlayback,
  type OwnedPlaybackContext,
} from '@features/search/view/useOwnedPlayback';
import { useSaveTrack } from '@features/search/view/useSaveTrack';
import { useResolvedOwnedTrack } from '@features/search/view/useOwnedTrack';
import {
  saveControlLabel,
  saveControlState,
  type SaveInput,
  type SaveState,
} from '@features/search/core/saveTrack';
import {
  createTestQueryClient,
  createPlaybackWrapper,
  signInTestUser,
} from '@testing/queryHarness';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES } from '@testing/eventRoutes';

beforeEach(() => {
  recordLogs();
});

const { __http } = require('@testing/doubles/fetch.js');

const PILL_UNOWNED_COUNT = 2;
const HELD_OPACITY = 0.6;
const RETRY_PRESS_COUNT = 2;

interface SaveRowProps {
  title: string;
  artist: string;
}

describe('SaveAllPill', () => {
  function renderPill(unownedCount: number, saving: boolean): jest.Mock {
    const onSave = jest.fn();
    render(<SaveAllPill unownedCount={unownedCount} saving={saving} onSave={onSave} />);
    return onSave;
  }

  describe('SaveAllPill', () => {
    it('starts a save-all run when tapped with unowned tracks', () => {
      const onSave = renderPill(PILL_UNOWNED_COUNT, false);

      fireEvent.press(screen.getByTestId('detail-save-all'));

      expect(onSave).toHaveBeenCalledTimes(1);
    });

    it('ignores taps while a save-all run is in flight', () => {
      const onSave = renderPill(PILL_UNOWNED_COUNT, true);

      fireEvent.press(screen.getByTestId('detail-save-all'));
      fireEvent.press(screen.getByTestId('detail-save-all'));

      expect(onSave).not.toHaveBeenCalled();
    });

    it('announces disabled but never busy while saving', () => {
      renderPill(PILL_UNOWNED_COUNT, true);

      const state = stateOf(screen.getByTestId('detail-save-all'));
      expect(state.disabled).toBe(true);
      expect(state.busy).not.toBe(true);
    });

    it('renders nothing when every track is already owned', () => {
      renderPill(0, false);

      expect(screen.queryByTestId('detail-save-all')).toBeNull();
    });
  });
});

describe('SavePillShell', () => {
  describe('SavePillShell', () => {
    it('exposes the caller label, testID and content', () => {
      render(<SaveAllPill unownedCount={4} saving={false} onSave={jest.fn()} />);

      expect(screen.getByLabelText('Save 4 tracks to your library')).toBeTruthy();
      expect(screen.getByTestId('detail-save-all')).toBeTruthy();
      expect(screen.getByText('Save 4')).toBeTruthy();
    });

    it('announces exactly the accessibility state the caller passes', () => {
      render(<TrackSavePill save="saving" onSave={jest.fn()} title="Midnight City" />);

      const state = stateOf(screen.getByTestId('detail-save'));
      expect(state.disabled).toBe(true);
      expect(state.busy).toBe(true);
    });

    it('calls onPress when tapped while enabled and interactive', () => {
      const onSave = jest.fn();
      render(<SaveAllPill unownedCount={2} saving={false} onSave={onSave} />);

      fireEvent.press(screen.getByTestId('detail-save-all'));

      expect(onSave).toHaveBeenCalledTimes(1);
    });

    it('ignores taps while disabled', () => {
      const onSave = jest.fn();
      render(<SaveAllPill unownedCount={2} saving onSave={onSave} />);

      fireEvent.press(screen.getByTestId('detail-save-all'));

      expect(onSave).not.toHaveBeenCalled();
    });
  });
});

describe('TrackSaveControl', () => {
  const TITLE = 'Midnight City';

  const ARTIST = 'M83';

  const pressEvent = { stopPropagation: () => {} };

  function request(): CreateTrackRequest {
    return {
      title: TITLE,
      artist: ARTIST,
      album: null,
      duration_seconds: null,
      artwork_url: null,
      isrc: null,
      year: null,
      genre: null,
      album_artist: null,
      track_number: null,
      source_url: null,
    };
  }

  const quickSaveContext: OwnedPlaybackContext = {
    title: null,
    image: null,
    enrich: (track) => track,
    retryEntryPoint: 'album_row',
  };

  function saveInput(): SaveInput {
    return { body: request(), identityKey: fixtureIdentityKey(TITLE, ARTIST) };
  }

  function quickSaveTrack(): DiscoveryResult {
    return discoveryResultFactory.build({
      kind: 'track',
      title: TITLE,
      subtitle: ARTIST,
      image_url: null,
      confidence: 'high',
      sources: [],
      extras: {},
    });
  }

  function QuickSaveRow(): React.ReactElement {
    const save = useSaveTrack();
    const { onQuickSave } = useOwnedPlayback([], quickSaveContext, save);
    return (
      <TrackSaveControl
        testID="quick-save"
        owned={null}
        title={TITLE}
        identityKey={fixtureIdentityKey(TITLE, ARTIST)}
        onPress={() => onQuickSave(quickSaveTrack())}
      />
    );
  }

  function requestFor(title: string, artist: string): CreateTrackRequest {
    return { ...request(), title, artist };
  }

  function SaveRow({ title, artist }: SaveRowProps): React.ReactElement {
    const save = useSaveTrack();
    return (
      <TrackSaveControl
        testID="quick-save"
        owned={null}
        title={title}
        identityKey={fixtureIdentityKey(title, artist)}
        onPress={() =>
          save.mutate({
            body: requestFor(title, artist),
            identityKey: fixtureIdentityKey(title, artist),
          })
        }
      />
    );
  }

  beforeEach(async () => {
    await signInTestUser();
    __http.replyAll({ status: 204 });
    testAcquisition.trackStatus.getState().reset();
  });

  afterEach(() => {
    testAcquisition.trackStatus.getState().reset();
  });

  describe('TrackSaveControl propagation', () => {
    it('stops the press from reaching the enclosing row', () => {
      const stopPropagation = jest.fn();
      const onPress = jest.fn();
      render(
        <TrackSaveControl
          testID="quick-save"
          owned={null}
          title={TITLE}
          identityKey={fixtureIdentityKey(TITLE, ARTIST)}
          onPress={onPress}
        />,
        { wrapper: createPlaybackWrapper(createTestQueryClient()) },
      );
      fireEvent.press(screen.getByTestId('quick-save'), { stopPropagation });
      expect(stopPropagation).toHaveBeenCalledTimes(1);
      expect(onPress).toHaveBeenCalledTimes(1);
    });
  });

  describe('TrackSaveControl quick-save re-entrancy', () => {
    it('fires a single createTrack POST when the save glyph is double-tapped before the mutation settles', async () => {
      __http.reply('POST /v1/tracks', { status: 500 });
      const queryClient = createTestQueryClient({ mutations: true });
      render(<QuickSaveRow />, { wrapper: createPlaybackWrapper(queryClient) });

      const control = screen.getByTestId('quick-save');
      act(() => {
        fireEvent.press(control, pressEvent);
        fireEvent.press(control, pressEvent);
      });

      await waitFor(() => expect(__http.countFor('POST /v1/tracks')).toBeGreaterThan(0));
      expect(__http.countFor('POST /v1/tracks')).toBe(1);
    });
  });

  describe('TrackSaveControl identity collision', () => {
    const SAVED_TITLE = 'Encore';
    const SAVED_ARTIST = 'Jay Z Interlude';
    const OTHER_TITLE = 'Encore Jay Z';
    const OTHER_ARTIST = 'Interlude';

    function trackResponse() {
      return trackResponseFactory.build({
        id: asTrackId('srv-encore'),
        title: SAVED_TITLE,
        artist: SAVED_ARTIST,
        album: null,
        duration_seconds: null,
        added_at: '2024-01-01T00:00:00Z',
        acquisition_status: 'ready',
        artwork_url: null,
        failure_reason: null,
        year: null,
        genre: null,
        track_number: null,
        album_artist: null,
        isrc: null,
        audio_ref: null,
      });
    }

    it('does not show a different, unsaved track as saved when its title/artist space-collides', async () => {
      __http.reply('POST /v1/tracks', { status: 200, json: trackResponse() });
      __http.reply(EVENT_ROUTES, { status: 202 });
      const queryClient = createTestQueryClient({ mutations: true });

      const saved = render(<SaveRow title={SAVED_TITLE} artist={SAVED_ARTIST} />, {
        wrapper: createPlaybackWrapper(queryClient),
      });
      await act(async () => {
        fireEvent.press(screen.getByTestId('quick-save'), pressEvent);
      });
      await waitFor(() => expect(screen.getByLabelText(`${SAVED_TITLE} in library`)).toBeTruthy());
      saved.unmount();

      render(<SaveRow title={OTHER_TITLE} artist={OTHER_ARTIST} />, {
        wrapper: createPlaybackWrapper(queryClient),
      });

      expect(screen.getByLabelText(`Save ${OTHER_TITLE}`)).toBeTruthy();
      expect(screen.queryByLabelText(`${OTHER_TITLE} in library`)).toBeNull();
    });
  });

  describe('TrackSaveControl under a Save all run', () => {
    function ClaimedRow(): React.ReactElement {
      const save = useSaveTrack();
      return (
        <TrackSaveControl
          testID="quick-save"
          owned={null}
          title={TITLE}
          identityKey={fixtureIdentityKey(TITLE, ARTIST)}
          savingInBatch
          onPress={() => save.mutate(saveInput())}
        />
      );
    }

    it('does not write the track again when its claimed row is pressed', async () => {
      __http.reply('POST /v1/tracks', { status: 500 });
      render(<ClaimedRow />, {
        wrapper: createPlaybackWrapper(createTestQueryClient({ mutations: true })),
      });

      await act(async () => {
        fireEvent.press(screen.getByTestId('quick-save'), pressEvent);
      });

      expect(__http.countFor('POST /v1/tracks')).toBe(0);
    });

    it('reads as already saving rather than as an untouched track', () => {
      render(<ClaimedRow />, {
        wrapper: createPlaybackWrapper(createTestQueryClient({ mutations: true })),
      });

      expect(screen.getByLabelText(`${TITLE} downloading`)).toBeTruthy();
      expect(screen.queryByLabelText(`Save ${TITLE}`)).toBeNull();
    });
  });

  describe('TrackSaveControl quick-save failure', () => {
    it('surfaces a retry/failure state on the row when the save mutation fails', async () => {
      __http.fail('POST /v1/tracks');
      const queryClient = createTestQueryClient({ mutations: true });
      render(<QuickSaveRow />, { wrapper: createPlaybackWrapper(queryClient) });

      await act(async () => {
        fireEvent.press(screen.getByTestId('quick-save'), pressEvent);
      });

      await waitFor(() => expect(screen.getByLabelText(`Retry saving ${TITLE}`)).toBeTruthy());
      expect(screen.queryByLabelText(`Save ${TITLE}`)).toBeNull();
    });
  });

  describe('TrackSaveControl stamped-owned vs identity-only agreement', () => {
    const OWNED_TITLE = 'Ivy';
    const OWNED_ARTIST = 'Frank Ocean';
    const STAMPED_ID = asTrackId('stamped-ivy');
    const FOREIGN_ID = asTrackId('foreign-ivy');

    const stamped: OwnedTrack = { trackId: STAMPED_ID, acquisitionStatus: 'ready' };
    const identityKey = fixtureIdentityKey(OWNED_TITLE, OWNED_ARTIST);

    function DetailRowProbe(): React.ReactElement {
      const owned = useResolvedOwnedTrack(stamped, identityKey);
      return <Text>{saveControlState(owned)}</Text>;
    }

    it("shows the row's own stamped status, not a foreign identity link, and matches the detail-row rule", () => {
      testAcquisition.trackStatus.getState().link(identityKey, FOREIGN_ID);
      testAcquisition.trackStatus
        .getState()
        .patch(FOREIGN_ID, { acquisitionStatus: 'pending', failureMessage: null });

      render(
        <>
          <TrackSaveControl
            testID="owned-save"
            owned={stamped}
            title={OWNED_TITLE}
            identityKey={identityKey}
            onPress={() => {}}
          />
          <DetailRowProbe />
        </>,
        { wrapper: TestDetailProvider },
      );

      expect(screen.getByLabelText(`${OWNED_TITLE} in library`)).toBeTruthy();
      expect(screen.queryByLabelText(`${OWNED_TITLE} downloading`)).toBeNull();

      expect(screen.getByText(saveControlState(stamped))).toBeTruthy();
      expect(
        screen.getByLabelText(saveControlLabel(saveControlState(stamped), OWNED_TITLE)),
      ).toBeTruthy();
    });
  });

  describe('TrackSaveControl press dim', () => {
    const DIM_TITLE = 'Nightcall';
    const DIM_ARTIST = 'Kavinsky';

    function holdDown(testID: string): void {
      fireEvent(screen.getByTestId(testID), 'responderGrant', {
        persist: () => {},
        nativeEvent: {
          touches: [],
          changedTouches: [],
          identifier: 1,
          locationX: 0,
          locationY: 0,
          pageX: 0,
          pageY: 0,
          timestamp: Date.now(),
        },
        currentTarget: { measure: () => {} },
      });
    }

    function opacityWhileHeld(testID: string): unknown {
      holdDown(testID);
      return styleOf(screen.getByTestId(testID)).opacity;
    }

    it('dims while held down when the track can still be saved', () => {
      render(
        <TrackSaveControl
          testID="dim-probe"
          owned={null}
          title={DIM_TITLE}
          identityKey={fixtureIdentityKey(DIM_TITLE, DIM_ARTIST)}
          onPress={() => {}}
        />,
        { wrapper: TestDetailProvider },
      );

      expect(opacityWhileHeld('dim-probe')).toBe(HELD_OPACITY);
    });

    it('stays at full opacity while held down once the track is in the library', () => {
      render(
        <TrackSaveControl
          testID="dim-probe"
          owned={{ trackId: asTrackId('owned-nightcall'), acquisitionStatus: 'ready' }}
          title={DIM_TITLE}
          identityKey={fixtureIdentityKey(DIM_TITLE, DIM_ARTIST)}
          onPress={() => {}}
        />,
        { wrapper: TestDetailProvider },
      );

      expect(opacityWhileHeld('dim-probe')).toBeUndefined();
    });
  });

  describe('TrackSaveControl tap guard', () => {
    const ROW_TITLE = 'Oblivion';
    const ROW_ARTIST = 'Grimes';

    function renderRow(owned: OwnedTrack | null): jest.Mock {
      const onPress = jest.fn();
      render(
        <TrackSaveControl
          testID="guard-row"
          owned={owned}
          title={ROW_TITLE}
          identityKey={fixtureIdentityKey(ROW_TITLE, ROW_ARTIST)}
          onPress={onPress}
        />,
        { wrapper: TestDetailProvider },
      );
      fireEvent.press(screen.getByTestId('guard-row'), pressEvent);
      return onPress;
    }

    it('saves an unsaved track when its row control is tapped', () => {
      expect(renderRow(null)).toHaveBeenCalledTimes(1);
      expect(screen.getByLabelText(`Save ${ROW_TITLE}`)).toBeTruthy();
    });

    it('retries a failed track when its row control is tapped', () => {
      const onPress = renderRow({
        trackId: asTrackId('failed-oblivion'),
        acquisitionStatus: 'failed',
        retryable: true,
        failureMessage: 'network error',
      });

      expect(onPress).toHaveBeenCalledTimes(1);
      expect(screen.getByLabelText(`Retry saving ${ROW_TITLE}`)).toBeTruthy();
    });

    it('ignores a tap while the track is downloading', () => {
      const onPress = renderRow({
        trackId: asTrackId('pending-oblivion'),
        acquisitionStatus: 'pending',
      });

      expect(onPress).not.toHaveBeenCalled();
      expect(screen.getByLabelText(`${ROW_TITLE} downloading`)).toBeTruthy();
    });

    it('ignores a tap once the track is in the library', () => {
      const onPress = renderRow({
        trackId: asTrackId('ready-oblivion'),
        acquisitionStatus: 'ready',
      });

      expect(onPress).not.toHaveBeenCalled();
      expect(screen.getByLabelText(`${ROW_TITLE} in library`)).toBeTruthy();
    });
  });

  describe('TrackSaveControl after a fast-failing retry', () => {
    it('lets a failed track be pressed again once a retry patched pending then failed in one act', () => {
      const trackId = asTrackId('failed-again');
      const failed = {
        acquisitionStatus: 'failed' as const,
        failureMessage: 'boom',
        retryable: true,
      };
      testAcquisition.trackStatus.getState().patch(trackId, failed);
      const onPress = jest.fn();
      render(
        <TrackSaveControl
          testID="retry-row"
          owned={{ trackId, ...failed }}
          title={TITLE}
          identityKey={fixtureIdentityKey(TITLE, ARTIST)}
          onPress={onPress}
        />,
        { wrapper: TestDetailProvider },
      );

      fireEvent.press(screen.getByTestId('retry-row'), pressEvent);
      act(() => {
        testAcquisition.trackStatus
          .getState()
          .patch(trackId, { acquisitionStatus: 'pending', failureMessage: null });
        testAcquisition.trackStatus.getState().patch(trackId, failed);
      });
      fireEvent.press(screen.getByTestId('retry-row'), pressEvent);

      expect(onPress).toHaveBeenCalledTimes(RETRY_PRESS_COUNT);
    });
  });
});

describe('TrackSavePill', () => {
  const TITLE = 'Midnight City';

  function renderPill(save: SaveState): jest.Mock {
    const onSave = jest.fn();
    render(<TrackSavePill save={save} onSave={onSave} title={TITLE} />);
    return onSave;
  }

  function pill(): ReturnType<typeof screen.getByRole> {
    return screen.getByRole('button');
  }

  function pillIsDisabled(): boolean {
    return stateOf(pill()).disabled === true;
  }

  describe('TrackSavePill labels', () => {
    it('offers to save an unsaved track', () => {
      renderPill('add');

      expect(screen.getByLabelText(`Save ${TITLE}`)).toBeTruthy();
      expect(within(pill()).getByText('Save')).toBeTruthy();
      expect(pillIsDisabled()).toBe(false);
    });

    it('shows the plain save affordance, disabled, for a track with no known artist', () => {
      renderPill('disabled');

      expect(screen.getByLabelText(`Save ${TITLE}`)).toBeTruthy();
      expect(within(pill()).getByText('Save')).toBeTruthy();
      expect(pillIsDisabled()).toBe(true);
    });

    it('announces a download in progress while saving', () => {
      renderPill('saving');

      expect(screen.getByLabelText(`${TITLE} downloading`)).toBeTruthy();
      expect(within(pill()).getByText('Saving…')).toBeTruthy();
      expect(pillIsDisabled()).toBe(true);
    });

    it('announces library membership once saved', () => {
      renderPill('ready');

      expect(screen.getByLabelText(`${TITLE} in library`)).toBeTruthy();
      expect(within(pill()).getByText('Saved')).toBeTruthy();
      expect(pillIsDisabled()).toBe(true);
    });

    it('offers a retry after a failed save', () => {
      renderPill('failed');

      expect(screen.getByLabelText(`Retry saving ${TITLE}`)).toBeTruthy();
      expect(within(pill()).getByText('Retry')).toBeTruthy();
      expect(pillIsDisabled()).toBe(false);
    });

    it('names a permanent refusal and offers no retry', () => {
      renderPill('rejected');

      expect(screen.getByLabelText(`Couldn't save ${TITLE}`)).toBeTruthy();
      expect(within(pill()).getByText("Can't save")).toBeTruthy();
      expect(pillIsDisabled()).toBe(true);
    });
  });

  describe('TrackSavePill tap guard', () => {
    it('saves when tapped on an unsaved track', () => {
      const onSave = renderPill('add');

      fireEvent.press(pill());

      expect(onSave).toHaveBeenCalledTimes(1);
    });

    it('retries when tapped after a failed save', () => {
      const onSave = renderPill('failed');

      fireEvent.press(pill());

      expect(onSave).toHaveBeenCalledTimes(1);
    });

    it.each<SaveState>(['disabled', 'saving', 'ready', 'rejected'])(
      'ignores a tap while %s',
      (save) => {
        const onSave = renderPill(save);

        fireEvent.press(pill());
        fireEvent.press(pill());

        expect(onSave).not.toHaveBeenCalled();
      },
    );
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
    act(() => {
      testAcquisition.trackStatus.getState().reset();
    });
  });

  it("TrackSaveControl stops showing A's 'in library' state and reverts to a savable control once B signs in", async () => {
    const account = await signInAsA();
    const savedId = asTrackId('track-owned-by-a');
    testAcquisition.trackStatus
      .getState()
      .patch(savedId, { acquisitionStatus: 'ready', failureMessage: null });
    testAcquisition.trackStatus
      .getState()
      .link(fixtureIdentityKey('Song Title', 'The Artist'), savedId);

    render(
      <TrackSaveControl
        owned={null}
        onPress={() => undefined}
        title="Song Title"
        identityKey={fixtureIdentityKey('Song Title', 'The Artist')}
      />,
      { wrapper: TestDetailProvider },
    );
    expect(screen.getByLabelText('Song Title in library')).toBeTruthy();

    account.switchToB();

    expect(screen.queryByLabelText('Song Title in library')).toBeNull();
    expect(screen.getByLabelText('Save Song Title')).toBeTruthy();

    account.unmount();
  });
});
