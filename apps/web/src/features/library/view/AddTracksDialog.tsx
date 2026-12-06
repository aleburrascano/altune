import { useId, useState } from 'react';
import { useInfiniteQuery } from '@tanstack/react-query';
import { Dialog, countLabel, useDebouncedValue } from '@shared/ui';
import { trackLine } from '@features/library/core/display';
import { searchableText } from '@features/library/core/libraryView';
import { loadedItems, tracksOptions } from '@features/library/core/queries';
import type { PlaylistDetail } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { PagedBody } from '@features/library/view/PagedBody';
import { useAddToPlaylist } from '@features/library/view/usePlaylistMutations';

const QUERY_DEBOUNCE_MS = 300;
const ALL_TRACKS = { by: 'all' } as const;
const NONE_PICKED: readonly string[] = [];

interface AddTracksDialogProps {
  playlist: PlaylistDetail;
  onClose: () => void;
}

export function AddTracksDialog({ playlist, onClose }: AddTracksDialogProps) {
  const ids = useId();
  const { library } = useLibraryPorts();
  const [text, setText] = useState('');
  const [picked, setPicked] = useState(NONE_PICKED);
  const q = searchableText(useDebouncedValue(text, QUERY_DEBOUNCE_MS));
  const query = useInfiniteQuery(tracksOptions(library, ALL_TRACKS, q, 'recent'));
  const tracks = loadedItems(query.data);
  const add = useAddToPlaylist();
  const inPlaylist = new Set(playlist.tracks.map((track) => track.id));

  function toggle(trackId: string): void {
    setPicked((current) =>
      current.includes(trackId) ? current.filter((id) => id !== trackId) : [...current, trackId],
    );
  }

  return (
    <Dialog title={`Add tracks to ${playlist.name}`} onClose={onClose}>
      <div className="grid gap-1">
        <label htmlFor={`${ids}-q`}>Search your tracks</label>
        <input
          id={`${ids}-q`}
          type="search"
          className="field"
          autoComplete="off"
          value={text}
          onChange={(event) => {
            setText(event.target.value);
          }}
        />
      </div>
      <div className="dialog-scroll grid gap-2">
        <PagedBody
          query={query}
          count={tracks.length}
          noun="tracks"
          emptyText={q === '' ? 'Your library has no tracks yet.' : 'No tracks match.'}
        >
          <ul className="result-list">
            {tracks.map((track) => {
              const already = inPlaylist.has(track.id);
              return (
                <li key={track.id} className="library-row">
                  <input
                    id={`${ids}-${track.id}`}
                    type="checkbox"
                    checked={already || picked.includes(track.id)}
                    disabled={already}
                    onChange={() => {
                      toggle(track.id);
                    }}
                  />
                  <label htmlFor={`${ids}-${track.id}`} className="pick-label">
                    <span className="result-title">{track.title}</span>
                    <span className="muted result-line">
                      {trackLine(track)}
                      {already && ' · In playlist'}
                    </span>
                  </label>
                </li>
              );
            })}
          </ul>
        </PagedBody>
      </div>
      {add.failure !== null && (
        <p role="alert" className="alert">
          {add.failure}
        </p>
      )}
      <div className="dialog-actions">
        <button type="button" className="button" onClick={onClose}>
          Cancel
        </button>
        <button
          type="button"
          className="button button-primary"
          disabled={picked.length === 0 || add.busy}
          onClick={() => {
            add.run({ playlistId: playlist.id, trackIds: picked }, onClose);
          }}
        >
          {add.busy ? 'Adding…' : `Add ${countLabel(picked.length, 'track')}`}
        </button>
      </div>
    </Dialog>
  );
}
