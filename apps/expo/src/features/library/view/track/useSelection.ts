import { useState } from 'react';
import type { TrackId, TrackResponse } from '@shared/catalog';
import { useSelection, type Selection } from '@features/library/view/useSelection';
import { useLibraryOffline } from '@features/library/view/library/useOffline';
import {
  useTrackMenu,
  type TrackMenuController,
  type TrackMenuOptions,
} from '@features/library/view/track/useMenu';
import type { DangerAction } from '@features/library/view/trackMenuItems';
import {
  buildSelectionActions,
  type SelectionAction,
} from '@features/library/view/selectionActions';

export type TrackSelectionOptions = TrackMenuOptions & {
  selectionDanger: {
    label: string;
    onRemove: (ids: readonly TrackId[], clear: () => void) => void;
  };
};

export type TrackSelectionController = TrackMenuController & {
  selection: Selection;
  bulkSheetVisible: boolean;
  closeBulkSheet: () => void;
  selectedIds: (tracks: readonly TrackResponse[]) => TrackId[];
  selectionActionsFor: (tracks: readonly TrackResponse[]) => SelectionAction[];
  allSelected: (tracks: readonly TrackResponse[]) => boolean;
  toggleSelectAll: (tracks: readonly TrackResponse[]) => void;
};

export function useTrackSelection(opts: TrackSelectionOptions): TrackSelectionController {
  const selection = useSelection();
  const menu = useTrackMenu(opts);
  const { openBulkSheet, ...bulkSheet } = useBulkSheet(selection);
  const selectionActionsFor = useSelectionActionsFor({ selection, opts, openBulkSheet });
  return { ...menu, ...bulkSheet, ...selectionQueries(selection), selection, selectionActionsFor };
}

type RemoveSelected = TrackSelectionOptions['selectionDanger'];

interface SelectionActionDeps {
  selection: Selection;
  opts: TrackSelectionOptions;
  openBulkSheet: () => void;
}

function selectedIds(selection: Selection, tracks: readonly TrackResponse[]): TrackId[] {
  const ids: TrackId[] = [];
  for (const t of tracks) {
    if (selection.has(t.id)) ids.push(t.id);
  }
  return ids;
}

function allSelected(selection: Selection, tracks: readonly TrackResponse[]): boolean {
  return tracks.length > 0 && tracks.every((t) => selection.has(t.id));
}

function toggleSelectAll(selection: Selection, tracks: readonly TrackResponse[]): void {
  if (allSelected(selection, tracks)) {
    selection.clear();
  } else {
    selection.selectAll(tracks.map((t) => t.id));
  }
}

function selectionQueries(
  selection: Selection,
): Pick<TrackSelectionController, 'selectedIds' | 'allSelected' | 'toggleSelectAll'> {
  return {
    selectedIds: (tracks) => selectedIds(selection, tracks),
    allSelected: (tracks) => allSelected(selection, tracks),
    toggleSelectAll: (tracks) => toggleSelectAll(selection, tracks),
  };
}

function useBulkSheet(selection: Selection) {
  const [bulkSheetVisible, setBulkSheetVisible] = useState(false);
  function openBulkSheet() {
    setBulkSheetVisible(true);
  }
  function closeBulkSheet() {
    setBulkSheetVisible(false);
    selection.clear();
  }
  return { bulkSheetVisible, openBulkSheet, closeBulkSheet };
}

function removeSelectedAction(
  selection: Selection,
  tracks: readonly TrackResponse[],
  removeSelected: RemoveSelected,
): DangerAction {
  return {
    label: removeSelected.label,
    onPress: () => removeSelected.onRemove(selectedIds(selection, tracks), selection.clear),
  };
}

function selectionActionOptions(deps: SelectionActionDeps, tracks: readonly TrackResponse[]) {
  return {
    queue: deps.opts.queue,
    onAddToPlaylist: deps.openBulkSheet,
    onDone: deps.selection.clear,
    danger: removeSelectedAction(deps.selection, tracks, deps.opts.selectionDanger),
    showFailure: deps.opts.showFailure,
  };
}

function useSelectionActionsFor(
  deps: SelectionActionDeps,
): TrackSelectionController['selectionActionsFor'] {
  const offline = useLibraryOffline();
  return (tracks) =>
    buildSelectionActions(
      tracks.filter((t) => deps.selection.has(t.id)),
      { offline, ...selectionActionOptions(deps, tracks) },
    );
}
