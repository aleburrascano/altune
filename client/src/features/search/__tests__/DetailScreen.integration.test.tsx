import { render, screen } from '@testing-library/react-native';
import { asTrackId, type DiscoveryResult } from '@shared/catalog';
import {
  discoveryResultFactory,
  discoverySearchResponseFactory,
  listTracksResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import { runSignOutCleanups } from '@testing/testServices';

import { DetailScreen } from '@features/search/view/DetailScreen';
import {
  createRecordingPorts,
  createTestQueryClient,
  createPlaybackWrapper,
  idlePlayback,
  signInTestUser,
} from '@testing/queryHarness';

import { handoffFor } from '@features/search/__tests__/screenHandoff';
import { recordingNavigator } from '@features/search/__tests__/recordingNavigator';

const { __http } = require('@testing/doubles/fetch.js');

const SEARCH = 'GET /v1/discovery/search';
const ALBUM_TRACKS = 'GET /v1/discovery/albums/deezer/d1/tracks';
const ARTIST_CONTENT = 'GET /v1/discovery/artists/deezer/a1/content';
const LIBRARY_TRACKS = 'GET /v1/tracks';

function resolved(kind: 'album' | 'artist', title: string, subtitle: string | null, id: string) {
  return discoveryResultFactory.build({
    kind,
    title,
    subtitle,
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'deezer', external_id: id, url: `https://d/${id}` }],
    extras: {},
  });
}

function discoveredTrack(title: string, subtitle: string, id: string) {
  return discoveryResultFactory.build({
    kind: 'track',
    title,
    subtitle,
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'deezer', external_id: id, url: `https://d/${id}` }],
    extras: {},
  });
}

function libraryTrack(id: string, title: string, artist: string, album: string) {
  return trackResponseFactory.build({
    id: asTrackId(id),
    title,
    artist,
    album,
    duration_seconds: 271,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: 'ready',
    artwork_url: null,
    failure_reason: null,
    year: 1977,
    genre: null,
    track_number: 1,
    album_artist: artist,
    isrc: null,
    audio_ref: null,
  });
}

function replyWithCatalogue(): void {
  __http.replyAll({ status: 200, json: { items: [], total: 0 } });
  __http.reply(SEARCH, {
    status: 200,
    json: discoverySearchResponseFactory.build({
      query: 'q',
      query_norm: 'q',
      results: [
        resolved('album', 'Rumours', 'Fleetwood Mac', 'd1'),
        resolved('artist', 'Boards of Canada', null, 'a1'),
      ],
    }),
  });
  __http.reply(ALBUM_TRACKS, {
    status: 200,
    json: {
      items: [discoveredTrack('Dreams', 'Fleetwood Mac', 'd-dreams')],
      provider_name: 'deezer',
      status: 'ok',
    },
  });
  __http.reply(ARTIST_CONTENT, {
    status: 200,
    json: {
      top_tracks: {
        items: [discoveredTrack('Dayvan Cowboy', 'Boards of Canada', 'd-dayvan')],
        provider_name: 'deezer',
        status: 'ok',
      },
      albums: { items: [], provider_name: 'deezer', status: 'ok' },
    },
  });
  __http.reply(LIBRARY_TRACKS, {
    status: 200,
    json: listTracksResponseFactory.build({
      items: [
        libraryTrack('trk-chain', 'The Chain', 'Fleetwood Mac', 'Rumours'),
        libraryTrack(
          'trk-roygbiv',
          'Roygbiv',
          'Boards of Canada',
          'Music Has the Right to Children',
        ),
      ],
      limit: 200,
      offset: 0,
      has_more: false,
    }),
  });
}

function libraryResult(kind: 'album' | 'artist'): DiscoveryResult {
  return kind === 'album'
    ? discoveryResultFactory.build({
        kind: 'album',
        title: 'Rumours',
        subtitle: 'Fleetwood Mac',
        image_url: null,
        confidence: 'high',
        sources: [],
        extras: {},
      })
    : discoveryResultFactory.build({
        kind: 'artist',
        title: 'Boards of Canada',
        subtitle: null,
        image_url: null,
        confidence: 'high',
        sources: [],
        extras: {},
      });
}

function renderDetail(result: DiscoveryResult): void {
  const handoff = handoffFor(result, '/library/detail', 'search-1');
  render(<DetailScreen handoff={handoff} tabRoot="library" navigator={recordingNavigator()} />, {
    wrapper: createPlaybackWrapper(
      createTestQueryClient({ mutations: true }),
      idlePlayback,
      createRecordingPorts(),
    ),
  });
}

beforeEach(async () => {
  runSignOutCleanups();
  await signInTestUser();
  replyWithCatalogue();
});

describe('DetailScreen after the resolver backfills a library result its sources', () => {
  it('lists the resolved album tracks instead of the library-only ones', async () => {
    renderDetail(libraryResult('album'));

    expect(await screen.findByText('Dreams')).toBeTruthy();
    expect(screen.queryByText('The Chain')).toBeNull();
  });

  it('shows the resolved artist top tracks instead of the library-only ones', async () => {
    renderDetail(libraryResult('artist'));

    expect(await screen.findByText('Dayvan Cowboy')).toBeTruthy();
    expect(screen.getByText('POPULAR TRACKS')).toBeTruthy();
    expect(screen.queryByText('Roygbiv')).toBeNull();
  });
});
