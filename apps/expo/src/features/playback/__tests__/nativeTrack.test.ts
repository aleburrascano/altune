import { trackPlayerMocks } from '@testing/fakes/trackPlayerDouble';
import { unvalidatedTrackId } from '@testing/typedDoubles';
import { asTrackId } from '@shared/catalog';
import { ContractError } from '@shared/failure';
import {
  activeNativeTrackId,
  toNativeTrack as toNativeTrackIn,
} from '@features/playback/adapters/native/nativeTrack';
import { createTestPlaybackHttp, TEST_API_BASE } from '@testing/test/api';
import { testAppAuth, testLifecycle, testTelemetry } from '@testing/test/services';
import {
  createNativeSession,
  type NativeSession,
} from '@features/playback/adapters/native/nativeSession';
import { testStores } from '@features/playback/__tests__/fakes';
import { libraryTrack, previewTrack } from '@features/playback/__tests__/fixtures';

const PLACEHOLDER_URI = 'file:///assets/artwork-placeholder.png';

let session: NativeSession;

beforeEach(() => {
  session = createNativeSession({
    port: createTestPlaybackHttp({ pinnedUri: () => undefined }),
    lifecycle: testLifecycle,
    telemetry: testTelemetry,
    authSource: testAppAuth.source,
    stores: testStores(),
    artworkPlaceholderUri: () => PLACEHOLDER_URI,
  });
});

function toNativeTrack(
  track: Parameters<typeof toNativeTrackIn>[1],
  opts?: Parameters<typeof toNativeTrackIn>[2],
): ReturnType<typeof toNativeTrackIn> {
  return toNativeTrackIn(session, track, opts);
}

const player = trackPlayerMocks;

describe('toNativeTrack — identity and metadata', () => {
  it('carries the track key as the native id and the display metadata', () => {
    const track = libraryTrack({ title: 'Song One', artist: 'Band' });

    const native = toNativeTrack(track);

    expect(native.id).toBe('library:trk-1');
    expect(native.title).toBe('Song One');
    expect(native.artist).toBe('Band');
  });

  it('uses the track artwork when it has one', () => {
    const native = toNativeTrack(libraryTrack({ artworkUrl: 'https://cdn.example/art.jpg' }));

    expect(native.artwork).toBe('https://cdn.example/art.jpg');
  });

  it('substitutes the placeholder artwork when the track has none, never passing null through', () => {
    const withArt = toNativeTrack(libraryTrack({ artworkUrl: 'https://cdn.example/art.jpg' }));
    const withoutArt = toNativeTrack(libraryTrack({ artworkUrl: null }));

    expect(withoutArt.artwork).not.toBeNull();
    expect(withoutArt.artwork).not.toBe(withArt.artwork);
  });

  it('uses the placeholder the app installed when the track has no artwork', () => {
    const native = toNativeTrack(libraryTrack({ artworkUrl: null }));

    expect(native.artwork).toBe(PLACEHOLDER_URI);
  });
});

describe('toNativeTrack — url resolution', () => {
  it('prefers an explicit stream url over everything else', () => {
    const native = toNativeTrack(libraryTrack(), { streamUrl: 'file:///local/a.mp3' });

    expect(native.url).toBe('file:///local/a.mp3');
  });

  it('drops the auth headers when serving from an explicit stream url', () => {
    const native = toNativeTrack(libraryTrack(), {
      streamUrl: 'file:///local/a.mp3',
      headers: { Authorization: 'Bearer secret' },
    });

    expect(native.headers).toBeUndefined();
  });

  it('serves a preview track straight from its preview url', () => {
    const native = toNativeTrack(
      previewTrack({ source: { kind: 'preview', previewUrl: 'https://cdn.example/x.mp3' } }),
    );

    expect(native.url).toBe('https://cdn.example/x.mp3');
  });

  it.each([
    'file:///data/data/app.altune/files/token.json',
    'content://com.android.contacts/contacts/1',
    'http://cdn.example/x.mp3',
    'javascript:alert(1)',
    'data:audio/mpeg;base64,SUQz',
    '//cdn.example/x.mp3',
    'https://cdn.example/a\nfile:///etc/passwd',
    'https://',
  ])('refuses to aim the native player at non-https preview url %p (#1721)', (previewUrl) => {
    const track = previewTrack({ source: { kind: 'preview', previewUrl } });

    expect(() => toNativeTrack(track)).toThrow(ContractError);
  });

  it('resolves a library track without a stream url through the audio endpoint', () => {
    const track = libraryTrack({ source: { kind: 'library', trackId: asTrackId('trk-42') } });

    const native = toNativeTrack(track);

    expect(native.url).toBe(`${TEST_API_BASE}/v1/tracks/trk-42/audio`);
  });

  it.each(['a/b', 'a?b=1', 'a#frag', '../x/y?z#w'])(
    'refuses trackId %p smuggled past the brand rather than building another route (#944)',
    (trackId) => {
      const track = libraryTrack({
        source: { kind: 'library', trackId: unvalidatedTrackId(trackId) },
      });

      expect(() => toNativeTrack(track)).toThrow(ContractError);
    },
  );

  it('attaches the supplied auth headers to a library stream', () => {
    const native = toNativeTrack(libraryTrack(), { headers: { Authorization: 'Bearer secret' } });

    expect(native.headers).toEqual({ Authorization: 'Bearer secret' });
  });

  it('defaults a library stream to empty headers when none are supplied', () => {
    const native = toNativeTrack(libraryTrack());

    expect(native.headers).toEqual({});
  });
});

describe('activeNativeTrackId — reading back the id toNativeTrack wrote', () => {
  afterEach(() => {
    player.getActiveTrack!.mockReset();
  });

  it('hands back the key of the entry the player is on', async () => {
    const track = libraryTrack();
    player.getActiveTrack!.mockResolvedValue(toNativeTrack(track));

    await expect(activeNativeTrackId()).resolves.toBe('library:trk-1');
  });

  it('names no track when the player has none active', async () => {
    player.getActiveTrack!.mockResolvedValue(undefined);

    await expect(activeNativeTrackId()).resolves.toBeUndefined();
  });

  it('names no track when the player was torn down under the call', async () => {
    player.getActiveTrack!.mockRejectedValue(new Error('player is not initialized'));

    await expect(activeNativeTrackId()).resolves.toBeUndefined();
  });

  it('names no track when the active entry carries no id of ours', async () => {
    player.getActiveTrack!.mockResolvedValue({ url: 'https://cdn.example/x.mp3' });

    await expect(activeNativeTrackId()).resolves.toBeUndefined();
  });
});
