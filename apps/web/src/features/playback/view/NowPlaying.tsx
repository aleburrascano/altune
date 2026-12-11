import { failureMessage, repeatLabel } from '@features/playback/core/display';
import { SHORTCUT_HELP } from '@features/playback/core/shortcuts';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { LyricsPanel } from '@features/playback/view/LyricsPanel';
import type { PlayerOptionsActions } from '@features/playback/view/Options';
import { PlayerOptions } from '@features/playback/view/Options';
import type { QueueActions } from '@features/playback/view/QueueList';
import { QueueList } from '@features/playback/view/QueueList';
import { Scrubber } from '@features/playback/view/Scrubber';
import type { TransportActions } from '@features/playback/view/TransportButtons';
import { TransportButtons } from '@features/playback/view/TransportButtons';
import { strings } from '@generated/strings';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { Dialog, Thumb } from '@shared/ui';
import { useState } from 'react';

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
      <Dialog title={strings.playback.lyrics.title} onClose={onClose}>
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
    <Dialog title={strings.playback.nowPlaying.title} onClose={onClose}>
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
            {strings.common.retry.action}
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
          {strings.playback.shuffle.action}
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
          {strings.playback.lyrics.title}
        </button>
      </div>
      <PlayerOptions snapshot={snapshot} actions={actions} />
      <h3 className="section-title">{strings.playback.queue.upNext.title}</h3>
      <QueueList snapshot={snapshot} actions={actions} />
      <details>
        <summary>{strings.playback.shortcuts.title}</summary>
        {shortcuts === 'off' ? (
          <p className="muted">{strings.playback.shortcuts.off.body}</p>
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
          {strings.playback.nowPlaying.close.action}
        </button>
      </div>
    </Dialog>
  );
}
