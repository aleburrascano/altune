import { statusText, trackLine } from '@features/library/core/display';
import type { LibraryTrack } from '@features/library/core/types';
import type { Selection } from '@features/library/view/useSelection';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { ActionName } from '@shared/telemetry';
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
  readonly dangerOpenAction: ActionName;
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
              <ActionButton
                action="library-browse.track.play"
                className="button"
                aria-label={strings.library.track.play.label({ title: track.title })}
                onAct={() => {
                  actions.play(track);
                }}
              >
                {strings.library.track.play.action}
              </ActionButton>
              <ActionButton
                action="library-browse.track.queue"
                className="button"
                aria-label={strings.library.track.playNext.label({ title: track.title })}
                onAct={() => {
                  actions.queueNext(track);
                }}
              >
                {strings.library.queue.next.action}
              </ActionButton>
              <ActionButton
                action="library-browse.track.queue"
                className="button"
                aria-label={strings.library.track.queue.label({ title: track.title })}
                onAct={() => {
                  actions.queueLast(track);
                }}
              >
                {strings.library.queue.last.action}
              </ActionButton>
            </>
          )}
          {track.status === 'failed' && (
            <ActionButton
              action="acquisition.track.retry"
              className="button"
              aria-label={strings.library.track.retry.label({ title: track.title })}
              disabled={retrying}
              onGuardedAct={() => {
                actions.retry(track);
              }}
            >
              {retrying
                ? strings.library.track.retrying.status
                : strings.library.track.retry.action}
            </ActionButton>
          )}
          {track.status === 'ready' && (
            <ActionButton
              action="library-browse.track.reacquire"
              className="button"
              disabled={reacquiring}
              onGuardedAct={() => {
                actions.reacquire(track);
              }}
            >
              {reacquiring
                ? strings.library.track.reacquire.status
                : strings.library.track.reacquire.action}
            </ActionButton>
          )}
          <ActionButton
            action="library-browse.track-number.open"
            className="button"
            onAct={() => {
              actions.editNumber(track);
            }}
          >
            {strings.library.track.number.action}
          </ActionButton>
          {actions.move !== undefined && (
            <>
              <ActionButton
                action="playlists.track.reorder"
                className="button"
                disabled={actions.move.busy || !actions.move.canMove(track, UP)}
                onGuardedAct={() => {
                  actions.move?.move(track, UP);
                }}
              >
                {strings.library.playlist.moveUp.action}
              </ActionButton>
              <ActionButton
                action="playlists.track.reorder"
                className="button"
                disabled={actions.move.busy || !actions.move.canMove(track, DOWN)}
                onGuardedAct={() => {
                  actions.move?.move(track, DOWN);
                }}
              >
                {strings.library.playlist.moveDown.action}
              </ActionButton>
            </>
          )}
          <ActionButton
            action="playlists.picker.open"
            className="button"
            aria-label={strings.library.track.addToPlaylist.label({ title: track.title })}
            onAct={() => {
              actions.addToPlaylist(track);
            }}
          >
            {strings.library.addToPlaylist.action}
          </ActionButton>
          <ActionButton
            action={actions.dangerOpenAction}
            className="button"
            aria-label={actions.dangerLabelFor(track)}
            onAct={() => {
              actions.askDanger(track);
            }}
          >
            {actions.dangerLabel}
          </ActionButton>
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
