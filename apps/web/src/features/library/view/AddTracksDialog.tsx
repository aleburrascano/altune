import { trackLine } from '@features/library/core/display';
import { searchableText } from '@features/library/core/libraryView';
import { loadedItems, tracksOptions } from '@features/library/core/queries';
import type { PlaylistDetail } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { PagedBody } from '@features/library/view/PagedBody';
import { useAddToPlaylist } from '@features/library/view/usePlaylistMutations';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog, Notice, Thumb, useDebouncedValue } from '@shared/ui';
import { useInfiniteQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';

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
    <Dialog title={strings.library.addTracks.title({ name: playlist.name })} wide onClose={onClose}>
      <div className="form-field">
        <label htmlFor={`${ids}-q`}>{strings.library.addTracks.search.title}</label>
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
      <div className="dialog-scroll stack">
        <PagedBody
          query={query}
          count={tracks.length}
          failed={strings.library.tracks.failed}
          retryAction="playlists.add-tracks.retry"
          loadingText={strings.library.tracks.loading.status}
          emptyText={
            q === '' ? strings.library.addTracks.empty : strings.library.tracks.noMatch.empty
          }
        >
          <ul className="pick-list">
            {tracks.map((track) => {
              const already = inPlaylist.has(track.id);
              return (
                <li key={track.id}>
                  <label className="check pick-row">
                    <input
                      type="checkbox"
                      checked={already || picked.includes(track.id)}
                      disabled={already}
                      onChange={() => {
                        toggle(track.id);
                      }}
                    />
                    <Thumb url={track.artworkUrl} round="square" size="list" />
                    <span className="pick-text">
                      <span className="pick-name ellipsis">{track.title}</span>
                      <span className="pick-sub ellipsis">
                        {trackLine(track)}
                        {already && ` · ${strings.library.addTracks.inPlaylist.status}`}
                      </span>
                    </span>
                  </label>
                </li>
              );
            })}
          </ul>
        </PagedBody>
      </div>
      {add.failure !== null && <Notice kind="bad">{add.failure}</Notice>}
      <div className="dialog-actions">
        <ActionButton
          action="playlists.add-tracks.cancel"
          className="btn btn-quiet"
          onAct={onClose}
        >
          {strings.common.cancel.action}
        </ActionButton>
        <ActionButton
          action="playlists.track.add"
          className="btn btn-primary"
          disabled={picked.length === 0 || add.busy}
          onGuardedAct={() => {
            add.run({ playlistId: playlist.id, trackIds: picked }, onClose);
          }}
        >
          {add.busy
            ? strings.library.addTracks.pending.status
            : strings.library.addTracks.action({ count: picked.length })}
        </ActionButton>
      </div>
    </Dialog>
  );
}
