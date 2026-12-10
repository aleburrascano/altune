import type { ComponentProps } from 'react';

import type { ContextMenu } from '@shared/ui';
import type { DetailActions } from '@features/library/view/playlist/detail/types';

export type MenuItems = ComponentProps<typeof ContextMenu>['items'];

export type MenuEditProps = Pick<DetailActions, 'onAddTracks'> & {
  rename: Pick<DetailActions['rename'], 'startEditing'>;
};

function editItems(props: MenuEditProps): MenuItems {
  return [
    { label: 'Add Tracks', onPress: props.onAddTracks },
    { label: 'Rename Playlist', onPress: props.rename.startEditing },
  ];
}

export function menuItems(
  props: MenuEditProps,
  onDelete: () => void,
  offlineAction: MenuItems[number] | null,
): MenuItems {
  const danger: MenuItems[number] = { label: 'Delete Playlist', onPress: onDelete, tone: 'danger' };
  return [...editItems(props), offlineAction, danger].filter((item) => item !== null);
}
