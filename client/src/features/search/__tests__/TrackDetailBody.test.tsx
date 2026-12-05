import { asTrackId, asPlaylistId } from '@shared/catalog';
import {
  discoveryResultFactory,
  fixtureIdentityKey,
  playlistResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { stateOf } from '@testing/nodeProps';
import { parseJson, pushedHref, requestWhere } from '@testing/typedDoubles';
import React from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react-native';
import type { DiscoveryResult } from '@shared/catalog';

import { optimisticTrackId, toSaveInput } from '@features/search/core/saveTrack';
import { RelatedTracksSection } from '@features/search/view/RelatedTracksSection';
import { TrackDetailBody } from '@features/search/view/TrackDetailBody';
import type { LateralNavHandle } from '@features/search/view/useTrackDetailActions';
import { readDetailHandoff } from '@testing/testServices';
import {
  createRecordingPorts,
  createTestQueryClient,
  createPlaybackWrapper,
  idlePlayback,
  signInTestUser,
  type RecordingFeaturePorts,
} from '@testing/queryHarness';
import {
  navigatorWrapper,
  playbackWithNavigator,
  recordingNavigator,
} from '@features/search/__tests__/recordingNavigator';
import { EVENT_ROUTES } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const TEST_TIMEOUT_MS = 20000;
const SAVE_REQUESTS_AFTER_RETRY = 2;
const TAP_RETRY_TEXT = /Tap Retry\./;

jest.setTimeout(TEST_TIMEOUT_MS);

function resultCarriedBy(handoffId: string | string[] | undefined): string | null {
  return readDetailHandoff(handoffId)?.tapped.title ?? null;
}

const TITLE = 'Midnight City';
const ARTIST = 'M83';

function trackResult(): DiscoveryResult {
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

const lateralNav: LateralNavHandle = {
  navigateTo: async () => {},
  state: 'idle',
  error: null,
};

function renderDetail(): RecordingFeaturePorts {
  const ports = createRecordingPorts();
  const client = createTestQueryClient({ mutations: true });
  render(
    <TrackDetailBody
      chrome={{ title: TITLE, artworkUrl: null, onBack: () => {} }}
      picked={trackResult()}
      lateralNav={lateralNav}
      detailRoute="/discover/detail"
    />,
    { wrapper: playbackWithNavigator(client, idlePlayback, ports) },
  );
  return ports;
}

async function pressSave(): Promise<void> {
  await act(async () => {
    fireEvent.press(screen.getByTestId('detail-save'));
  });
}

function banner(): ReturnType<typeof within> {
  return within(screen.getByTestId('detail-save-error'));
}

function saveIsInteractive(): boolean {
  return stateOf(screen.getByTestId('detail-save')).disabled === false;
}

beforeEach(async () => {
  await signInTestUser();
  __http.replyAll({ status: 204 });
  testAcquisition.trackStatus.getState().reset();
});

afterEach(() => {
  testAcquisition.trackStatus.getState().reset();
});

const CORRELATION_ID_SHAPE = /^[0-9a-f]{16}$/;
const TAP_RETRY = /Tap Retry\./;
const COULDNT_SAVE = /Couldn't save this track\./;
const SERVER_FAULT_BODY = /Something went wrong on our end\./;
const OFFLINE_BODY = /Check your connection and try again\./;
const REQUEST_REFUSED = /We could not complete that request\./;

describe('TrackDetailBody save failure', () => {
  it('offers a retry and says so when the save failed for a transient reason', async () => {
    __http.reply('POST /v1/tracks', { status: 503 });
    const ports = renderDetail();

    await pressSave();

    await waitFor(() => expect(screen.getByTestId('detail-save-error')).toBeTruthy());
    expect(ports.detail.warnings).toContainEqual([
      '[detail] save track failed',
      expect.objectContaining({
        title: TITLE,
        retryable: true,
        corr_id: expect.stringMatching(CORRELATION_ID_SHAPE),
      }),
    ]);
    expect(banner().getByText(TAP_RETRY)).toBeTruthy();
    expect(banner().getByText(COULDNT_SAVE)).toBeTruthy();
    expect(banner().getByText(SERVER_FAULT_BODY)).toBeTruthy();
    expect(saveIsInteractive()).toBe(true);
    expect(screen.getByLabelText(`Retry saving ${TITLE}`)).toBeTruthy();
  });

  it('says the user is offline when the save never reached the server', async () => {
    __http.fail('POST /v1/tracks');
    renderDetail();

    await pressSave();

    await waitFor(() => expect(screen.getByTestId('detail-save-error')).toBeTruthy());
    expect(banner().getByText(OFFLINE_BODY)).toBeTruthy();
    expect(banner().getByText(TAP_RETRY)).toBeTruthy();
  });

  it('offers no retry and names the refusal when the save failed permanently', async () => {
    __http.reply('POST /v1/tracks', { status: 400, json: { code: 'duplicate_track' } });
    const ports = renderDetail();

    await pressSave();

    await waitFor(() => expect(screen.getByTestId('detail-save-error')).toBeTruthy());
    expect(ports.detail.warnings).toContainEqual([
      '[detail] save track failed',
      expect.objectContaining({ title: TITLE, retryable: false }),
    ]);
    expect(banner().getByText(REQUEST_REFUSED)).toBeTruthy();
    expect(saveIsInteractive()).toBe(false);
    expect(screen.queryByLabelText(`Retry saving ${TITLE}`)).toBeNull();
    expect(screen.getByLabelText(`Couldn't save ${TITLE}`)).toBeTruthy();
  });

  it('does not re-POST when the control for a permanently refused save is pressed again', async () => {
    __http.reply('POST /v1/tracks', { status: 400, json: { code: 'duplicate_track' } });
    renderDetail();

    await pressSave();
    await waitFor(() => expect(screen.getByTestId('detail-save-error')).toBeTruthy());
    await pressSave();

    expect(__http.countFor('POST /v1/tracks')).toBe(1);
  });
});

const OWNED_TITLE = 'Rollacoasta';
const OWNED_TRACK_ID = asTrackId('owned-track-1');

function renderOwnedFailedDetail(): void {
  const result: DiscoveryResult = {
    ...trackResult(),
    title: OWNED_TITLE,
    subtitle: 'Grip',
    extras: { owned_track_id: OWNED_TRACK_ID, owned_acquisition_status: 'failed' },
  };
  render(
    <TrackDetailBody
      chrome={{ title: OWNED_TITLE, artworkUrl: null, onBack: () => {} }}
      picked={result}
      lateralNav={lateralNav}
      detailRoute="/discover/detail"
    />,
    {
      wrapper: playbackWithNavigator(
        createTestQueryClient({ mutations: true }),
        idlePlayback,
        createRecordingPorts(),
      ),
    },
  );
}

describe('TrackDetailBody retry on an owned, failed track (#2852)', () => {
  it('hits the retry endpoint with the owned trackId, never a create', async () => {
    __http.reply(`POST /v1/tracks/${OWNED_TRACK_ID}/retry`, { status: 202 });
    renderOwnedFailedDetail();

    await pressSave();

    await waitFor(() => expect(__http.countFor(`POST /v1/tracks/${OWNED_TRACK_ID}/retry`)).toBe(1));
    expect(__http.countFor('POST /v1/tracks')).toBe(0);
  });

  it('shows the pill as downloading once the retry is dispatched', async () => {
    const acceptRetry = __http.hold(`POST /v1/tracks/${OWNED_TRACK_ID}/retry`, { status: 202 });
    renderOwnedFailedDetail();

    await pressSave();

    await waitFor(() => expect(screen.getByLabelText(`${OWNED_TITLE} downloading`)).toBeTruthy());
    await act(async () => acceptRetry());
  });
});

function renderDetailOf(result: DiscoveryResult, title: string = result.title): void {
  render(
    <TrackDetailBody
      chrome={{ title, artworkUrl: null, onBack: () => {} }}
      picked={result}
      lateralNav={lateralNav}
      detailRoute="/discover/detail"
    />,
    {
      wrapper: playbackWithNavigator(
        createTestQueryClient({ mutations: true }),
        idlePlayback,
        createRecordingPorts(),
      ),
    },
  );
}

function savedTrackResponse(acquisitionStatus: 'pending' | 'ready') {
  return trackResponseFactory.build({
    id: asTrackId('srv-midnight-city'),
    title: TITLE,
    artist: ARTIST,
    album: null,
    duration_seconds: null,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: acquisitionStatus,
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

describe('TrackDetailBody save tap guard', () => {
  it('sends nothing when save is pressed on a track with no known artist', async () => {
    __http.reply('POST /v1/tracks', { status: 503 });
    renderDetailOf({ ...trackResult(), subtitle: null });

    expect(saveIsInteractive()).toBe(false);
    await pressSave();

    expect(__http.countFor('POST /v1/tracks')).toBe(0);
  });

  it('sends nothing when save is pressed on a track already in the library', async () => {
    __http.reply('POST /v1/tracks', { status: 503 });
    renderDetailOf({
      ...trackResult(),
      extras: { owned_track_id: asTrackId('owned-ready-1'), owned_acquisition_status: 'ready' },
    });

    expect(screen.getByLabelText(`${TITLE} in library`)).toBeTruthy();
    expect(saveIsInteractive()).toBe(false);
    await pressSave();

    expect(__http.countFor('POST /v1/tracks')).toBe(0);
    expect(__http.countFor('POST /v1/tracks/owned-ready-1/retry')).toBe(0);
  });

  it('sends one save when the pill is tapped again while the first is still saving', async () => {
    const acceptSave = __http.hold('POST /v1/tracks', {
      status: 200,
      json: savedTrackResponse('pending'),
    });
    renderDetail();

    await pressSave();
    await waitFor(() => expect(screen.getByLabelText(`${TITLE} downloading`)).toBeTruthy());
    expect(saveIsInteractive()).toBe(false);
    await pressSave();

    expect(__http.countFor('POST /v1/tracks')).toBe(1);
    await act(async () => acceptSave());
  });
});

describe('TrackDetailBody retry after a failed save', () => {
  it('saves again on Retry and clears the failure once the retry is accepted', async () => {
    __http.replyOnce('POST /v1/tracks', { status: 503 });
    __http.reply('POST /v1/tracks', { status: 200, json: savedTrackResponse('pending') });
    __http.reply(EVENT_ROUTES, { status: 202 });
    renderDetail();

    await pressSave();
    await waitFor(() => expect(screen.getByLabelText(`Retry saving ${TITLE}`)).toBeTruthy());
    await pressSave();

    await waitFor(() => expect(screen.getByLabelText(`${TITLE} downloading`)).toBeTruthy());
    expect(__http.countFor('POST /v1/tracks')).toBe(SAVE_REQUESTS_AFTER_RETRY);
    expect(screen.queryByTestId('detail-save-error')).toBeNull();
  });

  it('keeps offering Retry when the retry fails again', async () => {
    __http.reply('POST /v1/tracks', { status: 503 });
    renderDetail();

    await pressSave();
    await waitFor(() => expect(screen.getByLabelText(`Retry saving ${TITLE}`)).toBeTruthy());
    await pressSave();

    await waitFor(() => expect(__http.countFor('POST /v1/tracks')).toBe(SAVE_REQUESTS_AFTER_RETRY));
    await waitFor(() => expect(screen.getByLabelText(`Retry saving ${TITLE}`)).toBeTruthy());
    expect(saveIsInteractive()).toBe(true);
    expect(banner().getByText(TAP_RETRY_TEXT)).toBeTruthy();
  });
});

describe('TrackDetailBody pins its router calls', () => {
  it('pushes the featuring route naming the tapped featured artist', async () => {
    const navigator = recordingNavigator();
    const { push } = navigator;

    render(
      <TrackDetailBody
        chrome={{ title: TITLE, artworkUrl: null, onBack: () => {} }}
        picked={{
          ...trackResult(),
          extras: { featured_artists: [{ name: 'Guest Artist', mbid: 'mb-guest' }] },
        }}
        lateralNav={lateralNav}
        detailRoute="/discover/detail"
      />,
      {
        wrapper: navigatorWrapper(
          navigator,
          createPlaybackWrapper(createTestQueryClient(), idlePlayback, createRecordingPorts()),
        ),
      },
    );

    fireEvent.press(screen.getByLabelText('Tracks featuring Guest Artist'));

    expect(push).toHaveBeenCalledWith({
      pathname: '/discover/featuring',
      params: { name: 'Guest Artist', mbid: 'mb-guest' },
    });
  });

  it('pushes the exact related track that was tapped', async () => {
    const navigator = recordingNavigator();
    const { push } = navigator;

    __http.reply('GET /v1/discovery/tracks/soundcloud/sc-1/related', {
      status: 200,
      json: {
        items: [
          discoveryResultFactory.build({
            kind: 'track',
            title: 'Related One',
            subtitle: 'Someone Else',
            image_url: null,
            confidence: 'high',
            sources: [],
            extras: {},
          }),
        ],
        provider_name: 'soundcloud',
        status: 'ok',
      },
    });

    const result: DiscoveryResult = {
      ...trackResult(),
      sources: [{ provider: 'soundcloud', external_id: 'sc-1', url: 'https://sc/sc-1' }],
    };

    render(<RelatedTracksSection picked={result} detailRoute="/discover/detail" />, {
      wrapper: navigatorWrapper(
        navigator,
        createPlaybackWrapper(createTestQueryClient(), idlePlayback, createRecordingPorts()),
      ),
    });

    fireEvent.press(await screen.findByTestId('detail-related-0'));

    expect(push).toHaveBeenCalledTimes(1);
    const href = pushedHref(push);
    expect(href.pathname).toBe('/discover/detail');
    expect(readDetailHandoff(href.params.handoff)?.tapped.title).toBe('Related One');
    expect(resultCarriedBy(href.params.handoff)).toBe('Related One');
  });
});

describe('TrackDetailBody add to playlist during a pending save', () => {
  it('resolves to the server-issued id, never the optimistic placeholder', async () => {
    const placeholderId = optimisticTrackId(toSaveInput(trackResult()));
    testAcquisition.trackStatus
      .getState()
      .patch(placeholderId, { acquisitionStatus: 'pending', failureMessage: null }, 'optimistic');
    testAcquisition.trackStatus.getState().link(fixtureIdentityKey(TITLE, ARTIST), placeholderId);
    __http.reply('POST /v1/tracks', { status: 201, json: savedTrackResponse('pending') });
    __http.reply('GET /v1/playlists', {
      status: 200,
      json: {
        items: [
          playlistResponseFactory.build({
            id: asPlaylistId('pl-1'),
            name: 'Night Drive',
            track_count: 0,
            preview_artwork_urls: [],
            created_at: '2024-01-01T00:00:00Z',
            updated_at: '2024-01-01T00:00:00Z',
          }),
        ],
        total: 1,
      },
    });
    __http.reply('POST /v1/playlists/pl-1/tracks/batch', {
      status: 200,
      json: { added: 1, skipped: 0 },
    });
    renderDetail();

    fireEvent.press(screen.getByTestId('detail-add-to-playlist'));
    fireEvent.press(await screen.findByTestId('add-to-playlist-pl-1'));

    await waitFor(() => expect(__http.countFor('POST /v1/playlists/pl-1/tracks/batch')).toBe(1));
    const batch = requestWhere((r) => r.path === '/v1/playlists/pl-1/tracks/batch');
    expect(parseJson(batch.body)).toEqual({ track_ids: ['srv-midnight-city'] });
  });
});
