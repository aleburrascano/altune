import { createElement, type ComponentProps } from 'react';

import { createShowFailure, platformDialogs } from '@shared/ui';
import {
  PlaylistsProvider as BridgedPlaylistsProvider,
  type PlaylistsPort,
} from '@features/library';
import { apiClientPlaylistsPort } from '@testing/apiClientPorts';
import { testLifecycle, testTelemetry, TestServices } from '@testing/test/services';
import { libraryPlaylists as bridgeLibraryPlaylists } from '@/mobile/bridges/playlistLibrary';

export { detailPlaylistSheet } from '@/mobile/bridges/searchToLibrary';

export function PlaylistsProvider(props: ComponentProps<typeof BridgedPlaylistsProvider>) {
  return createElement(TestServices, null, createElement(BridgedPlaylistsProvider, props));
}

export function libraryPlaylists(port: PlaylistsPort = apiClientPlaylistsPort) {
  return bridgeLibraryPlaylists(
    port,
    testLifecycle,
    createShowFailure({ telemetry: testTelemetry, dialogs: platformDialogs }),
  );
}
