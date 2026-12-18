import { failureNote } from '@features/library/core/display';
import { featuringPath, trackAlbumPath, trackArtistPath } from '@features/library/core/routes';
import type { FeaturedArtist, LibraryTrack } from '@features/library/core/types';
import type { NowPlaying } from '@features/library/ports/libraryPorts';
import { useNowPlaying } from '@features/library/view/useNowPlaying';
import type { Selection } from '@features/library/view/useSelection';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { ActionName } from '@shared/telemetry';
import {
  acquisitionStatusText,
  formatDate,
  formatDuration,
  Menu,
  MenuItem,
  Thumb,
} from '@shared/ui';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';

const UP = -1;
const DOWN = 1;
const GLYPH_PX = 16;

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
  readonly showDetails: (track: LibraryTrack) => void;
  readonly dangerOpenAction: ActionName;
  readonly dangerLabel: string;
  readonly askDanger: (track: LibraryTrack) => void;
}

export type RowNumbering = 'none' | 'position' | 'track';

interface TrackRowProps {
  track: LibraryTrack;
  position: number;
  numbering: RowNumbering;
  showAlbum: boolean;
  showAdded: boolean;
  actions: TrackRowActions;
  selection: Selection | null;
  playing: NowPlaying | null;
}

interface PlayingMarkProps {
  paused: boolean;
}

function PlayingMark({ paused }: PlayingMarkProps) {
  return (
    <span
      className={paused ? 'eq is-paused' : 'eq'}
      role="img"
      aria-label={strings.library.track.playing.label}
    >
      <i />
      <i />
      <i />
    </span>
  );
}

interface StatusCellProps {
  track: LibraryTrack;
  retrying: boolean;
  reacquiring: boolean;
  playing: NowPlaying | null;
}

function StatusPill({ track, retrying, reacquiring }: Omit<StatusCellProps, 'playing'>) {
  if (retrying) {
    return <span className="pill busy">{strings.library.track.retrying.status}</span>;
  }
  if (reacquiring) {
    return <span className="pill busy">{strings.library.track.reacquire.status}</span>;
  }
  switch (track.status) {
    case 'pending':
      return (
        <span className="pill busy">
          <Icon name="download" size={GLYPH_PX} />
          {acquisitionStatusText(track.status)}
        </span>
      );
    case 'failed':
      return (
        <span className="pill bad">
          <Icon name="errorCircle" size={GLYPH_PX} />
          {acquisitionStatusText(track.status)}
        </span>
      );
    case 'ready':
    case 'unknown':
      return <span className="caption">{acquisitionStatusText(track.status)}</span>;
  }
}

function StatusCell({ track, retrying, reacquiring, playing }: StatusCellProps) {
  const pill = <StatusPill track={track} retrying={retrying} reacquiring={reacquiring} />;
  if (playing === null) return pill;
  return (
    <span className="row-status">
      <PlayingMark paused={playing.paused} />
      {pill}
    </span>
  );
}

interface RowMenuProps {
  track: LibraryTrack;
  actions: TrackRowActions;
  retrying: boolean;
  reacquiring: boolean;
}

function RowMenu({ track, actions, retrying, reacquiring }: RowMenuProps) {
  const { move } = actions;
  return (
    <Menu
      compact
      label={strings.library.track.more.label({ title: track.title })}
      action="library-browse.track-menu.open"
      heading={`${track.title} · ${track.artist}`}
    >
      {(close) => (
        <>
          {track.status === 'ready' && (
            <>
              <MenuItem
                action="library-browse.track.play"
                icon="play"
                onAct={() => {
                  close();
                  actions.play(track);
                }}
              >
                {strings.library.track.play.action}
              </MenuItem>
              <MenuItem
                action="library-browse.track.queue"
                icon="next"
                onAct={() => {
                  close();
                  actions.queueNext(track);
                }}
              >
                {strings.library.queue.next.action}
              </MenuItem>
              <MenuItem
                action="library-browse.track.queue"
                icon="addToQueue"
                onAct={() => {
                  close();
                  actions.queueLast(track);
                }}
              >
                {strings.library.queue.last.action}
              </MenuItem>
              <MenuItem
                action="library-browse.track.reacquire"
                icon="replay"
                disabled={reacquiring}
                onGuardedAct={() => {
                  close();
                  actions.reacquire(track);
                }}
              >
                {reacquiring
                  ? strings.library.track.reacquire.status
                  : strings.library.track.reacquire.action}
              </MenuItem>
            </>
          )}
          {track.status === 'failed' && (
            <MenuItem
              action="acquisition.track.retry"
              icon="retry"
              disabled={retrying}
              onGuardedAct={() => {
                close();
                actions.retry(track);
              }}
            >
              {retrying
                ? strings.library.track.retrying.status
                : strings.library.track.retry.action}
            </MenuItem>
          )}
          <MenuItem
            action="library-browse.track-number.set"
            icon="sort"
            onAct={() => {
              close();
              actions.editNumber(track);
            }}
          >
            {strings.library.track.number.action}
          </MenuItem>
          {move !== undefined && (
            <>
              <MenuItem
                action="playlists.track.reorder"
                icon="chevronUp"
                disabled={move.busy || !move.canMove(track, UP)}
                onGuardedAct={() => {
                  close();
                  move.move(track, UP);
                }}
              >
                {strings.library.playlist.moveUp.action}
              </MenuItem>
              <MenuItem
                action="playlists.track.reorder"
                icon="chevronDown"
                disabled={move.busy || !move.canMove(track, DOWN)}
                onGuardedAct={() => {
                  close();
                  move.move(track, DOWN);
                }}
              >
                {strings.library.playlist.moveDown.action}
              </MenuItem>
            </>
          )}
          <MenuItem
            action="playlists.picker.open"
            icon="playlist"
            onAct={() => {
              close();
              actions.addToPlaylist(track);
            }}
          >
            {strings.library.addToPlaylist.action}
          </MenuItem>
          <MenuItem
            action="library-browse.track-details.open"
            icon="track"
            onAct={() => {
              close();
              actions.showDetails(track);
            }}
          >
            {strings.library.track.details.action}
          </MenuItem>
          <hr />
          <MenuItem
            danger
            action={actions.dangerOpenAction}
            icon={
              actions.dangerOpenAction === 'playlists.track-remove.open' ? 'removeCircle' : 'delete'
            }
            onAct={() => {
              close();
              actions.askDanger(track);
            }}
          >
            {actions.dangerLabel}
          </MenuItem>
        </>
      )}
    </Menu>
  );
}

interface MaybeLinkProps {
  to: string | null;
  children: ReactNode;
}

function MaybeLink({ to, children }: MaybeLinkProps) {
  if (to === null) return children;
  return (
    <Link to={to} className="quiet-link">
      {children}
    </Link>
  );
}

interface FeaturedLinksProps {
  artists: readonly FeaturedArtist[];
}

function FeaturedLinks({ artists }: FeaturedLinksProps) {
  if (artists.length === 0) return null;
  return (
    <>
      {` ${strings.library.track.featured.title} `}
      {artists.map((artist, index) => (
        <span key={`${String(index)}:${featuringPath(artist)}`}>
          {index > 0 && ', '}
          <Link
            to={featuringPath(artist)}
            className="quiet-link"
            aria-label={strings.library.track.featured.label({ name: artist.name ?? '' })}
          >
            {artist.name}
          </Link>
        </span>
      ))}
    </>
  );
}

function numberOf(numbering: RowNumbering, position: number, track: LibraryTrack): string {
  if (numbering === 'position') return String(position);
  if (numbering === 'track') return track.trackNumber === null ? '' : String(track.trackNumber);
  return '';
}

function TrackRow({
  track,
  position,
  numbering,
  showAlbum,
  showAdded,
  actions,
  selection,
  playing,
}: TrackRowProps) {
  const note = failureNote(track);
  const retrying = actions.isRetrying(track);
  const reacquiring = actions.isReacquiring(track);
  const selecting = selection?.selecting === true;
  const chosen = selecting && selection.isChosen(track);
  const cover = <Thumb url={track.artworkUrl} round="square" size="list" label={track.title} />;
  return (
    <tr
      aria-selected={selecting ? chosen : undefined}
      className={playing === null ? undefined : 'playing'}
    >
      {selecting && (
        <td className="c-sel">
          <label className="check">
            <input
              type="checkbox"
              aria-label={strings.library.track.select.label({ title: track.title })}
              checked={chosen}
              onChange={() => {
                selection.toggle(track);
              }}
            />
          </label>
        </td>
      )}
      {numbering !== 'none' && (
        <td className="c-idx num">
          {playing === null ? (
            numberOf(numbering, position, track)
          ) : (
            <PlayingMark paused={playing.paused} />
          )}
        </td>
      )}
      <td className="c-title">
        <div className="cell-title">
          {track.status === 'ready' ? (
            <ActionButton
              action="library-browse.track.play"
              className="art-play"
              aria-label={strings.library.track.play.label({ title: track.title })}
              onAct={() => {
                actions.play(track);
              }}
            >
              {cover}
              <span className="art-play-glyph">
                <Icon name="play" size={GLYPH_PX} />
              </span>
            </ActionButton>
          ) : (
            cover
          )}
          <div className="ellipsis">
            <span className="name ellipsis">{track.title}</span>
            <span className="sub ellipsis">
              <MaybeLink to={trackArtistPath(track)}>{track.artist}</MaybeLink>
              <FeaturedLinks artists={track.featuredArtists} />
              {track.album !== null && showAlbum && (
                <span className="phone-only">{` · ${track.album}`}</span>
              )}
            </span>
            {note !== null && <span className="sub fail-note ellipsis">{note}</span>}
          </div>
        </div>
      </td>
      {showAlbum && (
        <td className="c-album ellipsis">
          <MaybeLink to={trackAlbumPath(track)}>{track.album}</MaybeLink>
        </td>
      )}
      {showAdded && <td className="c-added num">{formatDate(track.addedAt)}</td>}
      <td className="c-status">
        <StatusCell
          track={track}
          retrying={retrying}
          reacquiring={reacquiring}
          playing={numbering === 'none' ? playing : null}
        />
      </td>
      <td className="c-time num">
        {track.durationSeconds === null ? '' : formatDuration(track.durationSeconds)}
      </td>
      <td className="c-act">
        {!selecting && (
          <>
            <span className="row-hover">
              <ActionButton
                action="playlists.picker.open"
                className="icon-btn sm"
                aria-label={strings.library.track.addToPlaylist.label({ title: track.title })}
                onAct={() => {
                  actions.addToPlaylist(track);
                }}
              >
                <Icon name="add" size={18} />
              </ActionButton>
            </span>
            <RowMenu
              track={track}
              actions={actions}
              retrying={retrying}
              reacquiring={reacquiring}
            />
          </>
        )}
      </td>
    </tr>
  );
}

interface TrackRowsProps {
  tracks: readonly LibraryTrack[];
  actions: TrackRowActions;
  selection?: Selection;
  numbering?: RowNumbering;
  showAlbum?: boolean;
  showAdded?: boolean;
}

export function TrackRows({
  tracks,
  actions,
  selection,
  numbering = 'none',
  showAlbum = true,
  showAdded = true,
}: TrackRowsProps) {
  const selecting = selection?.selecting === true;
  const nowPlaying = useNowPlaying();
  return (
    <div className="table-wrap">
      <table className="tracks" aria-label={strings.library.table.tracks.label}>
        <thead>
          <tr>
            {selecting && (
              <th className="c-sel">
                <span className="sr-only">{strings.library.table.selected.title}</span>
              </th>
            )}
            {numbering !== 'none' && <th className="c-idx">#</th>}
            <th>{strings.library.table.name.title}</th>
            {showAlbum && <th className="c-album">{strings.library.table.album.title}</th>}
            {showAdded && <th className="c-added">{strings.library.table.added.title}</th>}
            <th className="c-status">
              <span className="sr-only">{strings.library.table.status.title}</span>
            </th>
            <th className="c-time">{strings.library.table.time.title}</th>
            <th className="c-act">
              <span className="sr-only">{strings.library.table.actions.title}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {tracks.map((track, index) => (
            <TrackRow
              key={track.id}
              track={track}
              position={index + 1}
              numbering={numbering}
              showAlbum={showAlbum}
              showAdded={showAdded}
              actions={actions}
              selection={selection ?? null}
              playing={nowPlaying.trackId === track.id ? nowPlaying : null}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}
