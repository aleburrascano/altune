import type { Lyrics } from '@features/playback/core/lyrics';
import {
  activeLineIndex,
  lineLabel,
  lineText,
  lyricsView,
  SKELETON_LINE_COUNT,
} from '@features/playback/core/lyrics';
import type { QueueTrack } from '@features/playback/core/track';
import type { PlayerSnapshot } from '@features/playback/ports/player';
import { useLyrics } from '@features/playback/view/useLyrics';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { useEffect, useRef } from 'react';

interface LyricsPanelProps {
  track: QueueTrack;
  positionMs: PlayerSnapshot['positionMs'];
  onSeek: (positionMs: number) => void;
  onBack: () => void;
}

const SKELETON_LINES = Array.from({ length: SKELETON_LINE_COUNT }, (_, line) => line);

interface SyncedLyricsProps {
  lyrics: Lyrics;
  positionMs: number;
  onSeek: (positionMs: number) => void;
}

function SyncedLyrics({ lyrics, positionMs, onSeek }: SyncedLyricsProps) {
  const active = activeLineIndex(lyrics.syncedLines, positionMs);
  const activeRef = useRef<HTMLLIElement>(null);
  useEffect(() => {
    if (active >= 0) activeRef.current?.scrollIntoView({ block: 'center' });
  }, [active]);
  return (
    <ol className="lyrics-synced" aria-label={strings.playback.lyrics.title}>
      {lyrics.syncedLines.map((line, index) => (
        <li
          key={`${String(line.milliseconds)}-${String(index)}`}
          ref={index === active ? activeRef : undefined}
        >
          <ActionButton
            action="player-ui.lyrics.seek-line"
            className={index === active ? 'lyrics-line lyrics-line-active' : 'lyrics-line'}
            aria-current={index === active ? 'true' : undefined}
            aria-label={lineLabel(line)}
            title={strings.playback.lyrics.line.seek.title}
            onAct={() => {
              onSeek(line.milliseconds);
            }}
          >
            {lineText(line)}
          </ActionButton>
        </li>
      ))}
    </ol>
  );
}

interface CreditsProps {
  lyrics: Lyrics;
}

function Credits({ lyrics }: CreditsProps) {
  if (lyrics.writers.length === 0 && lyrics.copyright.length === 0) return null;
  return (
    <div className="lyrics-credits muted">
      {lyrics.writers.length > 0 && (
        <p>
          {strings.playback.lyrics.credits.writers.body({ writers: lyrics.writers.join(', ') })}
        </p>
      )}
      {lyrics.copyright.length > 0 && <p>{lyrics.copyright}</p>}
    </div>
  );
}

export function LyricsPanel({ track, positionMs, onSeek, onBack }: LyricsPanelProps) {
  const { state, retry } = useLyrics({ title: track.title, artist: track.artist });
  const view = lyricsView(state);
  const { lyrics } = state;
  return (
    <>
      <div className="player-now">
        <div className="result-main">
          <span className="result-title">{track.title}</span>
          <span className="muted result-line">{track.artist}</span>
        </div>
      </div>
      {view === 'loading' && (
        <div
          role="status"
          aria-label={strings.playback.lyrics.loading.label}
          className="lyrics-loading"
        >
          {SKELETON_LINES.map((line) => (
            <span key={line} className="lyrics-skeleton" />
          ))}
        </div>
      )}
      {view === 'error' && (
        <div role="alert" className="notice">
          <p className="alert">{strings.playback.lyrics.load.failed}</p>
          <ActionButton action="player-ui.lyrics.retry" className="button" onAct={retry}>
            {strings.common.retry.action}
          </ActionButton>
        </div>
      )}
      {view === 'unavailable' && (
        <p className="muted">{strings.playback.lyrics.unavailable.empty}</p>
      )}
      {view === 'synced' && lyrics !== null && (
        <SyncedLyrics lyrics={lyrics} positionMs={positionMs} onSeek={onSeek} />
      )}
      {view === 'plain' && lyrics !== null && <p className="lyrics-plain">{lyrics.plain.trim()}</p>}
      {(view === 'synced' || view === 'plain') && lyrics !== null && <Credits lyrics={lyrics} />}
      <div className="dialog-actions">
        <ActionButton action="player-ui.lyrics.back" className="button" onAct={onBack}>
          {strings.playback.lyrics.back.action}
        </ActionButton>
      </div>
    </>
  );
}
