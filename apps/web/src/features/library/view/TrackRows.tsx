import { statusText, trackLine } from '@features/library/core/display';
import type { LibraryTrack } from '@features/library/core/types';
import type { Selection } from '@features/library/view/useSelection';
import { strings } from '@generated/strings';
import { formatDuration, Thumb } from '@shared/ui';

const UP = -1;
const DOWN = 1;

export interface RowMove {
  readonly busy: boolean;
  readonly canMove: (track: LibraryTrack, step: -1 | 1) => boolean;
  readonly move: (track: LibraryTrack, step: -1 | 1) => void;
}

export interface TrackRowActions {
  readonly play: (track: LibraryTrack) => void;
  readonly queueNext: (track: LibraryTrack) => void;
  readonly queueLast: (track: LibraryTrack) => void;
  readonly retry: (track: LibraryTrack) => void;
  readonly isRetrying: (track: LibraryTrack) => boolean;
  readonly reacquire: (track: LibraryTrack) => void;
  readonly isReacquiring: (track: LibraryTrack) => boolean;
  readonly editNumber: (track: LibraryTrack) => void;
  readonly move?: RowMove;
  readonly addToPlaylist: (track: LibraryTrack) => void;
  readonly dangerLabel: string;
  readonly dangerLabelFor: (track: LibraryTrack) => string;
  readonly askDanger: (track: LibraryTrack) => void;
}

interface TrackRowProps {
  track: LibraryTrack;
  actions: TrackRowActions;
  selection: Selection | null;
}

function TrackRow({ track, actions, selection }: TrackRowProps) {
  const retrying = actions.isRetrying(track);
  const reacquiring = actions.isReacquiring(track);
  const length =
    track.durationSeconds === null ? '' : `${formatDuration(track.durationSeconds)} · `;
  return (
    <li className="result-row">
      {selection?.selecting === true && (
        <input
          type="checkbox"
          aria-label={strings.library.track.select.label({ title: track.title })}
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
                aria-label={strings.library.track.play.label({ title: track.title })}
                onClick={() => {
                  actions.play(track);
                }}
              >
                {strings.library.track.play.action}
              </button>
              <button
                type="button"
                className="button"
                aria-label={strings.library.track.playNext.label({ title: track.title })}
                onClick={() => {
                  actions.queueNext(track);
                }}
              >
                {strings.library.queue.next.action}
              </button>
              <button
                type="button"
                className="button"
                aria-label={strings.library.track.queue.label({ title: track.title })}
                onClick={() => {
                  actions.queueLast(track);
                }}
              >
                {strings.library.queue.last.action}
              </button>
            </>
          )}
          {track.status === 'failed' && (
            <button
              type="button"
              className="button"
              aria-label={strings.library.track.retry.label({ title: track.title })}
              disabled={retrying}
              onClick={() => {
                actions.retry(track);
              }}
            >
              {retrying
                ? strings.library.track.retrying.status
                : strings.library.track.retry.action}
            </button>
          )}
          {track.status === 'ready' && (
            <button
              type="button"
              className="button"
              disabled={reacquiring}
              onClick={() => {
                actions.reacquire(track);
              }}
            >
              {reacquiring
                ? strings.library.track.reacquire.status
                : strings.library.track.reacquire.action}
            </button>
          )}
          <button
            type="button"
            className="button"
            onClick={() => {
              actions.editNumber(track);
            }}
          >
            {strings.library.track.number.action}
          </button>
          {actions.move !== undefined && (
            <>
              <button
                type="button"
                className="button"
                disabled={actions.move.busy || !actions.move.canMove(track, UP)}
                onClick={() => {
                  actions.move?.move(track, UP);
                }}
              >
                {strings.library.playlist.moveUp.action}
              </button>
              <button
                type="button"
                className="button"
                disabled={actions.move.busy || !actions.move.canMove(track, DOWN)}
                onClick={() => {
                  actions.move?.move(track, DOWN);
                }}
              >
                {strings.library.playlist.moveDown.action}
              </button>
            </>
          )}
          <button
            type="button"
            className="button"
            aria-label={strings.library.track.addToPlaylist.label({ title: track.title })}
            onClick={() => {
              actions.addToPlaylist(track);
            }}
          >
            {strings.library.addToPlaylist.action}
          </button>
          <button
            type="button"
            className="button"
            aria-label={actions.dangerLabelFor(track)}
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
