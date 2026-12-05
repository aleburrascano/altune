import React from 'react';
import { renderHook } from '@testing-library/react-native';
import { asTrackId } from '@shared/catalog';
import { usePlayback, PlaybackContext } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';
import { makeIdlePlayback } from '@testing/factories';

interface WrapperProps {
  children: React.ReactNode;
}

const POSITION_MS = 1_000;
const DURATION_MS = 200_000;

function buildContextValue(): PlaybackContextValue {
  return makeIdlePlayback({
    status: 'playing',
    track: {
      source: { kind: 'library', trackId: asTrackId('track-1') },
      title: 'Test Track',
      artist: 'Test Artist',
      artworkUrl: null,
    },
    positionMs: POSITION_MS,
    durationMs: DURATION_MS,
  });
}

describe('usePlayback', () => {
  it('returns the exact value supplied by the nearest PlaybackContext provider', () => {
    const value = buildContextValue();
    function wrapper({ children }: WrapperProps) {
      return <PlaybackContext.Provider value={value}>{children}</PlaybackContext.Provider>;
    }

    const { result } = renderHook(() => usePlayback(), { wrapper });

    expect(result.current).toBe(value);
  });

  it('throws when rendered outside a PlaybackContext provider', () => {
    expect(() => renderHook(() => usePlayback())).toThrow();
  });
});
