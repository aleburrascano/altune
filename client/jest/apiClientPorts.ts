import type { PlaylistsPort } from '@features/playlists';
import { httpPlaylistsPort } from '@testing/testApi';

export const apiClientPlaylistsPort: PlaylistsPort = httpPlaylistsPort;
