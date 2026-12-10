import { Thumb, formatDuration } from '@shared/ui';
import { statusText, trackLine } from '@features/library/core/display';
import type { LibraryTrack } from '@features/library/core/types';
import type { Selection } from '@features/library/view/useSelection';

export interface TrackRowActions {
  readonly play: (track: LibraryTrack) => void;
  readonly queueNext: (track: LibraryTrack) => void;
  readonly queueLast: (track: LibraryTrack) => void;
  readonly retry: (track: LibraryTrack) => void;
  readonly isRetrying: (track: LibraryTrack) => boolean;
  readonly addToPlaylist: (track: LibraryTrack) => void;
  readonly dangerLabel: string;
  readonly askDanger: (track: LibraryTrack) => void;
}

interface TrackRowProps {
  track: LibraryTrack;
  actions: TrackRowActions;
  selection: Selection | null;
}

function TrackRow({ track, actions, selection }: TrackRowProps) {
  const retrying = actions.isRetrying(track);
  const length =
    track.durationSeconds === null ? '' : `${formatDuration(track.durationSeconds)} · `;
  return (
    <li className="result-row">
      {selection?.selecting === true && (
        <input
          type="checkbox"
          aria-label={`Select ${track.title}`}
          checked={selection.isChosen(track)}
          onChange={() => {
            selection.toggle(track);
          }}
        />
      )}
      <Thumb url={track.artworkUrl} round="square" />
      <div className="result-main">
        <span className="result-title">{track.title}</span>
        <span className="muted result-line">{trackLine(track)}</span>
        <span className="muted result-line">
          {length}
          {statusText(track.status)}
        </span>
      </div>
      {selection?.selecting !== true && (
        <div className="hit-controls">
          {track.status === 'ready' && (
            <>
              <button
                type="button"
                className="button"
                aria-label={`Play ${track.title}`}
                onClick={() => {
                  actions.play(track);
                }}
              >
                Play
              </button>
              <button
                type="button"
                className="button"
                aria-label={`Play ${track.title} next`}
                onClick={() => {
                  actions.queueNext(track);
                }}
              >
                Play next
              </button>
              <button
                type="button"
                className="button"
                aria-label={`Add ${track.title} to the queue`}
                onClick={() => {
                  actions.queueLast(track);
                }}
              >
                Add to queue
              </button>
            </>
          )}
          {track.status === 'failed' && (
            <button
              type="button"
              className="button"
              aria-label={`Retry downloading ${track.title}`}
              disabled={retrying}
              onClick={() => {
                actions.retry(track);
              }}
            >
              {retrying ? 'Retrying…' : 'Retry'}
            </button>
          )}
          <button
            type="button"
            className="button"
            aria-label={`Add ${track.title} to a playlist`}
            onClick={() => {
              actions.addToPlaylist(track);
            }}
          >
            Add to playlist
          </button>
          <button
            type="button"
            className="button"
            aria-label={`${actions.dangerLabel} ${track.title}`}
            onClick={() => {
              actions.askDanger(track);
            }}
          >
            {actions.dangerLabel}
          </button>
        </div>
      )}
    </li>
  );
}

interface TrackRowsProps {
  tracks: readonly LibraryTrack[];
  actions: TrackRowActions;
  selection?: Selection;
}

export function TrackRows({ tracks, actions, selection }: TrackRowsProps) {
  return (
    <ul className="result-list">
      {tracks.map((track) => (
        <TrackRow key={track.id} track={track} actions={actions} selection={selection ?? null} />
      ))}
    </ul>
  );
}
