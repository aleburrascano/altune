import { useState } from 'react';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { Dialog, Thumb } from '@shared/ui';
import { failureMessage, repeatLabel } from '@features/playback/core/display';
import { SHORTCUT_HELP } from '@features/playback/core/shortcuts';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { LyricsPanel } from '@features/playback/view/LyricsPanel';
import { PlayerOptions } from '@features/playback/view/PlayerOptions';
import type { PlayerOptionsActions } from '@features/playback/view/PlayerOptions';
import { QueueList } from '@features/playback/view/QueueList';
import type { QueueActions } from '@features/playback/view/QueueList';
import { Scrubber } from '@features/playback/view/Scrubber';
import { TransportButtons } from '@features/playback/view/TransportButtons';
import type { TransportActions } from '@features/playback/view/TransportButtons';

type NowPlayingActions = TransportActions &
  QueueActions &
  PlayerOptionsActions &
  Pick<Player, 'seek' | 'toggleShuffle' | 'cycleRepeat' | 'retry'>;

interface NowPlayingProps {
  snapshot: PlayerSnapshot;
  actions: NowPlayingActions;
  shortcuts: ShortcutsPreference;
  onClose: () => void;
}

export function NowPlaying({ snapshot, actions, shortcuts, onClose }: NowPlayingProps) {
  const { current, failure } = snapshot;
  const [showLyrics, setShowLyrics] = useState(false);
  if (current === null) return null;
  if (showLyrics) {
    return (
      <Dialog title="Lyrics" onClose={onClose}>
        <LyricsPanel
          track={current}
          positionMs={snapshot.positionMs}
          onSeek={actions.seek}
          onBack={() => {
            setShowLyrics(false);
          }}
        />
      </Dialog>
    );
  }
  return (
    <Dialog title="Now playing" onClose={onClose}>
      <div className="player-now">
        <Thumb url={current.artworkUrl} round="square" />
        <div className="result-main">
          <span className="result-title">{current.title}</span>
          <span className="muted result-line">{current.artist}</span>
        </div>
      </div>
      {failure !== null && (
        <div role="alert" className="notice">
          <p className="alert">{failureMessage(failure)}</p>
          <button type="button" className="button" onClick={actions.retry}>
            Try again
          </button>
        </div>
      )}
      <Scrubber
        positionMs={snapshot.positionMs}
        durationMs={snapshot.durationMs}
        onSeek={actions.seek}
      />
      <TransportButtons snapshot={snapshot} actions={actions} />
      <div className="player-modes">
        <button
          type="button"
          className="chip"
          aria-pressed={snapshot.shuffled}
          onClick={() => {
            actions.toggleShuffle();
          }}
        >
          Shuffle
        </button>
        <button
          type="button"
          className="chip"
          aria-pressed={snapshot.repeat !== 'off'}
          onClick={() => {
            actions.cycleRepeat();
          }}
        >
          {repeatLabel(snapshot.repeat)}
        </button>
        <button
          type="button"
          className="chip"
          onClick={() => {
            setShowLyrics(true);
          }}
        >
          Lyrics
        </button>
      </div>
      <PlayerOptions snapshot={snapshot} actions={actions} />
      <h3 className="section-title">Up next</h3>
      <QueueList snapshot={snapshot} actions={actions} />
      <details>
        <summary>Keyboard shortcuts</summary>
        {shortcuts === 'off' ? (
          <p className="muted">Keyboard shortcuts are off. Turn them on in Settings.</p>
        ) : (
          <dl className="facts">
            {SHORTCUT_HELP.map(([keys, what]) => (
              <div key={keys}>
                <dt className="muted">{keys}</dt>
                <dd>{what}</dd>
              </div>
            ))}
          </dl>
        )}
      </details>
      <div className="dialog-actions">
        <button type="button" className="button" onClick={onClose}>
          Close
        </button>
      </div>
    </Dialog>
  );
}
