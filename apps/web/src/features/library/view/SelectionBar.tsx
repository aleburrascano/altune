import { useState } from 'react';
import { ConfirmDialog, countLabel } from '@shared/ui';
import { playableOf } from '@features/library/core/display';
import { AddToPlaylistSheet } from '@features/library/view/AddToPlaylistSheet';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { useBulkDelete } from '@features/library/view/useBulkDelete';
import type { Selection } from '@features/library/view/useSelection';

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
  const noun = countLabel(count, 'track');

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
    <div role="toolbar" aria-label="Selected tracks" className="grid gap-2 selection-bar">
      <div className="title-row">
        <p role="status">{count} selected</p>
        <div className="hit-controls">
          <button type="button" className="button" onClick={selection.toggleAll}>
            {selection.everything ? 'Deselect all' : 'Select all'}
          </button>
          <button type="button" className="button" onClick={selection.cancel}>
            Cancel
          </button>
        </div>
      </div>
      <div className="hit-controls">
        <button
          type="button"
          className="button"
          disabled={nothing}
          onClick={() => {
            setOpen('playlist');
          }}
        >
          Add to playlist
        </button>
        <button type="button" className="button" disabled={ready.length === 0} onClick={queueReady}>
          Add to queue
        </button>
        <button
          type="button"
          className="button button-danger"
          disabled={nothing}
          onClick={() => {
            bulk.reset();
            setOpen('delete');
          }}
        >
          Delete
        </button>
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
          title="Delete tracks"
          message={`Delete ${noun} from your library? This cannot be undone.`}
          confirmLabel="Delete"
          busy={bulk.busy}
          failure={bulk.failure}
          onConfirm={bulk.run}
          onClose={close}
        />
      )}
    </div>
  );
}
