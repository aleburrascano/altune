import type { ComponentProps, ReactElement } from 'react';

import type { DiscoveryResult } from '@shared/catalog';
import { toAlbumCards } from '@features/search/core/detailRows';
import { AlbumRail as AlbumRailView } from '@features/search/view/album/Rail';
import { DiscographySections as DiscographySectionsView } from '@features/search/view/DiscographySections';

interface PressesAlbum {
  onAlbumPress: (album: DiscoveryResult) => void;
}

type AlbumRailProps = Omit<ComponentProps<typeof AlbumRailView>, 'items'> &
  PressesAlbum & { items: readonly DiscoveryResult[] };

type DiscographySectionsProps = PressesAlbum & { albums: readonly DiscoveryResult[] };

export function AlbumRail({ items, onAlbumPress, ...rest }: AlbumRailProps): ReactElement {
  return <AlbumRailView items={toAlbumCards(items, onAlbumPress)} {...rest} />;
}

export function DiscographySections({
  albums,
  onAlbumPress,
}: DiscographySectionsProps): ReactElement | null {
  return <DiscographySectionsView albums={toAlbumCards(albums, onAlbumPress)} />;
}
