import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { PlaylistsProvider, usePlaylistsPort } from '@features/library/view/playlists/Provider';
import { createMemoryPlaylistsPort } from '@testing/fakes/library/inMemoryPlaylistsPort';
interface WrapperProps {
  children: ReactNode;
}

describe('usePlaylistsPort', () => {
  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => usePlaylistsPort())).toThrow('no playlists port provided');
  });

  it('hands back the port the provider was given', () => {
    const port = createMemoryPlaylistsPort();
    function wrapper({ children }: WrapperProps) {
      return <PlaylistsProvider port={port}>{children}</PlaylistsProvider>;
    }

    const { result } = renderHook(() => usePlaylistsPort(), { wrapper });

    expect(result.current).toBe(port);
  });
});
