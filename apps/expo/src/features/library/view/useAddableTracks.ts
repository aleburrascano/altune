import type { TrackId, TrackResponse } from '@shared/catalog';
import { useLibrarySearch } from '@features/library/view/library/useSearch';
import { useLibraryTracks } from '@features/library/view/library/useTracks';
import { useSelection, type Selection } from '@features/library/view/useSelection';
import { useTrackRows } from '@features/library/view/track/useRows';
import type { TrackRowData } from '@features/library/core/library/rows';

export type SearchApi = ReturnType<typeof useLibrarySearch>;
type TracksQuery = ReturnType<typeof useLibraryTracks>;

export interface AddableTracksProps {
  visible: boolean;
  existingTrackIds: readonly TrackId[];
  adding: boolean;
  onAdd: (trackIds: readonly TrackId[]) => void;
  onClose: () => void;
}

interface TracksState {
  search: SearchApi;
  selection: Selection;
  query: TracksQuery;
  existing: Set<TrackId>;
  addable: readonly TrackResponse[];
  rows: readonly TrackRowData[];
}

interface TracksActions {
  allSelected: boolean;
  isEmpty: boolean;
  canConfirm: boolean;
  close: () => void;
  confirm: () => void;
}

interface AddableTracksList {
  search: SearchApi;
  selection: Selection;
  existing: Set<TrackId>;
  rows: readonly TrackRowData[];
  addableIds: readonly TrackId[];
  isLoading: boolean;
  isFetchingNextPage: boolean;
  onEndReached: TracksQuery['onEndReached'];
}

export type AddableTracksState = AddableTracksList & TracksActions;

function addableOf(tracks: readonly TrackResponse[], existing: Set<TrackId>): TrackResponse[] {
  return tracks.filter((t) => !existing.has(t.id));
}

function closeOf(selection: Selection, search: SearchApi, onClose: () => void): () => void {
  return () => {
    selection.clear();
    search.onClear();
    onClose();
  };
}

function confirmOf(selection: Selection, onAdd: AddableTracksProps['onAdd']): () => void {
  return () => {
    if (selection.count === 0) return;
    onAdd(selection.ids);
  };
}

function useTracksQuery(search: SearchApi, visible: boolean): TracksQuery {
  return useLibraryTracks(search.query, 'recent', visible);
}

function useTracksState(props: AddableTracksProps): TracksState {
  const search = useLibrarySearch();
  const selection = useSelection();
  const query = useTracksQuery(search, props.visible);
  const existing = new Set(props.existingTrackIds);
  const { rows } = useTrackRows(query.tracks);
  return { search, selection, query, existing, addable: addableOf(query.tracks, existing), rows };
}

function deriveActions(state: TracksState, props: AddableTracksProps): TracksActions {
  const isEmpty = state.selection.count === 0;
  return {
    allSelected: state.addable.length > 0 && state.selection.count === state.addable.length,
    isEmpty,
    canConfirm: !isEmpty && !props.adding,
    close: closeOf(state.selection, state.search, props.onClose),
    confirm: confirmOf(state.selection, props.onAdd),
  };
}

export function useAddableTracks(props: AddableTracksProps): AddableTracksState {
  const state = useTracksState(props);
  return {
    search: state.search,
    selection: state.selection,
    existing: state.existing,
    rows: state.rows,
    addableIds: state.addable.map((t) => t.id),
    isLoading: state.query.isLoading,
    isFetchingNextPage: state.query.isFetchingNextPage,
    onEndReached: state.query.onEndReached,
    ...deriveActions(state, props),
  };
}
