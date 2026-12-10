import { TestDiscovery } from '@features/search/__tests__/fakes';
import type { ReactNode } from 'react';

import { act, renderHook } from '@testing-library/react-native';
import { asTrackId, type DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory, makeIdlePlayback } from '@testing/factories';

import { toResultRowModel } from '@features/search/core/resultRow';
import { usePreviewPlayback } from '@features/search/view/usePreviewPlayback';

type PlaybackContextValue = ReturnType<typeof makeIdlePlayback>;

const PREVIEW_URL = 'https://cdn.example/preview.mp3';

function resultFixture(overrides: Partial<DiscoveryResult> = {}): DiscoveryResult {
  const defaults = discoveryResultFactory.build({
    kind: 'track',
    title: 'The Title',
    subtitle: 'The Artist',
    image_url: 'https://img.example/a.jpg',
    confidence: 'high',
    sources: [{ provider: 'deezer', external_id: 'ext-1', url: 'https://x' }],
    extras: { preview_url: PREVIEW_URL },
  });
  return { ...defaults, ...overrides };
}

function makePlayback(overrides: Partial<PlaybackContextValue> = {}): PlaybackContextValue {
  return makeIdlePlayback(overrides);
}

function playingPreview(previewUrl: string): Partial<PlaybackContextValue> {
  return {
    status: 'playing',
    track: { source: { kind: 'preview', previewUrl }, title: 't', artist: 'a', artworkUrl: null },
  };
}

interface WrapperProps {
  children: ReactNode;
}

let feedback: jest.Mock;

function setup(result: DiscoveryResult, playback: PlaybackContextValue) {
  function Wrapper({ children }: WrapperProps) {
    return <TestDiscovery playback={playback}>{children}</TestDiscovery>;
  }
  const row = toResultRowModel(result, 0, jest.fn());
  return renderHook(() => usePreviewPlayback(row, feedback), { wrapper: Wrapper });
}

beforeEach(() => {
  feedback = jest.fn();
});

describe('usePreviewPlayback', () => {
  it('reports no preview for a non-track result even when extras carry a preview url', () => {
    const { result } = setup(resultFixture({ kind: 'album' }), makePlayback());

    expect(result.current).toEqual({ hasPreview: false });
  });

  it('reports no preview for a track without a preview url', () => {
    const { result } = setup(resultFixture({ extras: {} }), makePlayback());

    expect(result.current).toEqual({ hasPreview: false });
  });

  it('is playing only when this exact preview is the playing track', () => {
    const mine = setup(resultFixture(), makePlayback(playingPreview(PREVIEW_URL)));
    const other = setup(
      resultFixture(),
      makePlayback(playingPreview('https://cdn.example/other.mp3')),
    );
    const paused = setup(
      resultFixture(),
      makePlayback({ ...playingPreview(PREVIEW_URL), status: 'paused' }),
    );
    const library = setup(
      resultFixture(),
      makePlayback({
        status: 'playing',
        track: {
          source: { kind: 'library', trackId: asTrackId('t1') },
          title: 't',
          artist: 'a',
          artworkUrl: null,
        },
      }),
    );

    expect(mine.result.current).toMatchObject({ hasPreview: true, isPlaying: true });
    expect(other.result.current).toMatchObject({ hasPreview: true, isPlaying: false });
    expect(paused.result.current).toMatchObject({ hasPreview: true, isPlaying: false });
    expect(library.result.current).toMatchObject({ hasPreview: true, isPlaying: false });
  });

  it('starts this preview with the result metadata and a light haptic when not playing', () => {
    const playback = makePlayback();
    const { result } = setup(resultFixture({ subtitle: null }), playback);

    act(() => {
      if (result.current.hasPreview) result.current.togglePreview();
    });

    expect(playback.play).toHaveBeenCalledWith({
      source: { kind: 'preview', previewUrl: PREVIEW_URL },
      title: 'The Title',
      artist: '',
      artworkUrl: 'https://img.example/a.jpg',
    });
    expect(playback.pause).not.toHaveBeenCalled();
    expect(feedback).toHaveBeenCalledWith('light');
  });

  it('pauses instead of restarting when this preview is already playing', () => {
    const playback = makePlayback(playingPreview(PREVIEW_URL));
    const { result } = setup(resultFixture(), playback);

    act(() => {
      if (result.current.hasPreview) result.current.togglePreview();
    });

    expect(playback.pause).toHaveBeenCalledTimes(1);
    expect(playback.play).not.toHaveBeenCalled();
    expect(feedback).toHaveBeenCalledTimes(1);
  });
});
