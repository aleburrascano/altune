import { playableOf } from '@features/library/core/display';
import { AddToPlaylistSheet } from '@features/library/view/AddToPlaylistSheet';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { useBulkDelete } from '@features/library/view/useBulkDelete';
import type { Selection } from '@features/library/view/useSelection';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { ConfirmDialog } from '@shared/ui';
import { useState } from 'react';

type Open = 'playlist' | 'delete' | null;

interface SelectionBarProps {
  selection: Selection;
  onNotice: (notice: string | null) => void;
}

export function SelectionBar({ selection, onNotice }: SelectionBarProps) {
  const { playback } = useLibraryPorts();
  const [open, setOpen] = useState<Open>(null);
  const bulk = useBulkDelete(selection, () => {
    setOpen(null);
  });
  const count = selection.chosen.length;
  const nothing = count === 0;
  const ready = selection.chosen.map(playableOf).filter((track) => track !== null);
  const noun = strings.library.tracks.count({ count });

  function close(): void {
    bulk.reset();
    setOpen(null);
  }

  function queueReady(): void {
    let notice: string | null = null;
    for (const track of ready) notice = playback.queue({ where: 'last', track }).notice;
    onNotice(notice);
    selection.cancel();
  }

  return (
    <div
      role="toolbar"
      aria-label={strings.library.selection.toolbar.label}
      className="grid gap-2 selection-bar"
    >
      <div className="title-row">
        <p role="status">{strings.library.selection.selected.status({ count })}</p>
        <div className="hit-controls">
          <ActionButton
            action="library-selection.select-all"
            className="button"
            onAct={selection.toggleAll}
          >
            {selection.everything
              ? strings.library.selection.deselectAll.action
              : strings.library.selection.selectAll.action}
          </ActionButton>
          <ActionButton
            action="library-selection.cancel"
            className="button"
            onAct={selection.cancel}
          >
            {strings.common.cancel.action}
          </ActionButton>
        </div>
      </div>
      <div className="hit-controls">
        <ActionButton
          action="library-selection.playlist.add"
          className="button"
          disabled={nothing}
          onAct={() => {
            setOpen('playlist');
          }}
        >
          {strings.library.addToPlaylist.action}
        </ActionButton>
        <ActionButton
          action="library-selection.queue"
          className="button"
          disabled={ready.length === 0}
          onAct={queueReady}
        >
          {strings.library.queue.last.action}
        </ActionButton>
        <ActionButton
          action="library-selection.delete.open"
          className="button button-danger"
          disabled={nothing}
          onAct={() => {
            bulk.reset();
            setOpen('delete');
          }}
        >
          {strings.library.delete.action}
        </ActionButton>
      </div>
      {open === 'playlist' && (
        <AddToPlaylistSheet
          trackIds={selection.chosen.map((track) => track.id)}
          label={noun}
          onClose={() => {
            setOpen(null);
            selection.cancel();
          }}
        />
      )}
      {open === 'delete' && (
        <ConfirmDialog
          title={strings.library.selection.delete.title}
          message={strings.library.selection.delete.confirm({ count })}
          confirmLabel={strings.library.delete.action}
          busy={bulk.busy}
          failure={bulk.failure}
          confirmAction="library-selection.delete.confirm"
          cancelAction="library-selection.delete.cancel"
          onConfirm={() => {
            bulk.run();
          }}
          onClose={close}
        />
      )}
    </div>
  );
}
