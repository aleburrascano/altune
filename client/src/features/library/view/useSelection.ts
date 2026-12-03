import { useState, useEffect } from 'react';
import { parseTrackIds, type TrackId, type TrackResponse } from '@shared/catalog';

export type Selection = {
  active: boolean;
  ids: TrackId[];
  count: number;
  has: (id: TrackId) => boolean;
  begin: (id: TrackId) => void;
  toggle: (id: TrackId) => void;
  selectAll: (ids: TrackId[]) => void;
  clear: () => void;
};

type SelectionView = { active: boolean; revision: number };

const NOTHING_SELECTED: SelectionView = { active: false, revision: 0 };

function revised(view: SelectionView, active: boolean): SelectionView {
  return { active, revision: view.revision + 1 };
}

function toggleIn(selected: Set<TrackId>, id: TrackId): boolean {
  if (!selected.delete(id)) selected.add(id);
  return selected.size > 0;
}

function replaceAll(selected: Set<TrackId>, ids: TrackId[]): void {
  selected.clear();
  for (const id of ids) selected.add(id);
}

function readSelection(selected: Set<TrackId>, view: SelectionView) {
  return { active: view.active, ids: [...selected], count: selected.size };
}

export function useSelection(): Selection {
  const [selected] = useState(() => new Set<TrackId>());
  const [view, setView] = useState(NOTHING_SELECTED);
  const selecting = view.active;
  function record(active: boolean) {
    setView((current) => revised(current, active));
  }

  return {
    ...readSelection(selected, view),
    has: (id) => selected.has(id),
    begin: (id) => {
      if (selecting) return;
      selected.add(id);
      record(true);
    },
    toggle: (id) => record(toggleIn(selected, id)),
    selectAll: (ids) => {
      replaceAll(selected, ids);
      record(true);
    },
    clear: () => {
      selected.clear();
      record(false);
    },
  };
}

type Actions = Pick<Selection, 'clear' | 'selectAll'>;

function survivors(idsKey: string, tracks: TrackResponse[]): [TrackId[], TrackId[]] {
  const live = new Set<string>(tracks.map((t) => t.id));
  const current = parseTrackIds(idsKey.split('\n'));
  return [current, current.filter((id) => live.has(id))];
}

function reconcile(idsKey: string, tracks: TrackResponse[], actions: Actions): void {
  if (idsKey === '') return;
  const [current, kept] = survivors(idsKey, tracks);
  if (kept.length === current.length) return;
  if (kept.length === 0) actions.clear();
  else actions.selectAll(kept);
}

export function useReconcileSelection(selection: Selection, tracks: TrackResponse[]): void {
  const { ids, clear, selectAll } = selection;
  const idsKey = ids.join('\n');
  useEffect(() => {
    reconcile(idsKey, tracks, { clear, selectAll });
  }, [idsKey, tracks, clear, selectAll]);
}
