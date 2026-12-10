import { countLabel, type ContextMenuItem } from '@shared/ui';
import type { TrackResponse } from '@shared/catalog';
import type { TrackSelectionOverlayProps } from '@features/library/view/TrackSelectionOverlay';
import type { SelectionAction } from '@features/library/view/selectionActions';
import { useReconcileSelection } from '@features/library/view/useSelection';
import type { TrackSelectionController } from '@features/library/view/useTrackSelection';

const NO_MENU_ITEMS: readonly ContextMenuItem[] = [];
const NO_ACTIONS: readonly SelectionAction[] = [];

interface OverlayInput {
  controller: TrackSelectionController;
  tracks: readonly TrackResponse[];
  barVisible: boolean;
}

export function useTrackSelectionOverlay({
  controller,
  tracks,
  barVisible,
}: OverlayInput): TrackSelectionOverlayProps {
  const { selection, trackAction } = controller;
  useReconcileSelection(selection, tracks);
  const selectedIds = controller.selectedIds(tracks);
  return {
    barVisible,
    count: selectedIds.length,
    allSelected: controller.allSelected(tracks),
    onSelectAll: () => controller.toggleSelectAll(tracks),
    onCancel: selection.clear,
    actions: barVisible ? controller.selectionActionsFor(tracks) : NO_ACTIONS,
    bulkSheet: {
      visible: controller.bulkSheetVisible,
      label: `${selectedIds.length} ${countLabel(selectedIds.length, 'track')}`,
      selectedIds,
      onClose: controller.closeBulkSheet,
    },
    menu: {
      visible: trackAction != null,
      anchor: trackAction?.anchor,
      items: trackAction != null ? controller.trackMenuItems(trackAction.track) : NO_MENU_ITEMS,
      onClose: controller.closeTrackMenu,
    },
  };
}
