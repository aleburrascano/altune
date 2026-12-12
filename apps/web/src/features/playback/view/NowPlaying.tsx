import { repeatLabel } from '@features/playback/core/display';
import { SHORTCUT_HELP } from '@features/playback/core/shortcuts';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { FailureNotice } from '@features/playback/view/FailureNotice';
import { LyricsPanel } from '@features/playback/view/LyricsPanel';
import type { PlayerOptionsActions } from '@features/playback/view/Options';
import { OptionsSheet } from '@features/playback/view/OptionsSheet';
import type { QueueActions } from '@features/playback/view/QueueList';
import { QueueSheet } from '@features/playback/view/QueueSheet';
import { Scrubber } from '@features/playback/view/Scrubber';
import type { TransportActions } from '@features/playback/view/TransportButtons';
import { TransportButtons } from '@features/playback/view/TransportButtons';
import { useScreenView } from '@features/playback/view/useScreenView';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import type { ScreenName } from '@shared/telemetry';
import { Dialog, Thumb } from '@shared/ui';
import { useState } from 'react';

type NowPlayingActions = TransportActions &
  QueueActions &
  PlayerOptionsActions &
  Pick<Player, 'seek' | 'toggleShuffle' | 'cycleRepeat' | 'retry'>;

export type NowPlayingView = 'player' | 'queue' | 'options' | 'lyrics';

const SCREEN_OF_VIEW: Readonly<Record<NowPlayingView, ScreenName>> = {
  player: 'player',
  lyrics: 'player',
  queue: 'queue',
  options: 'player_options',
};

interface NowPlayingProps {
  snapshot: PlayerSnapshot;
  actions: NowPlayingActions;
  shortcuts: ShortcutsPreference;
  startOn: NowPlayingView;
  onClose: () => void;
}

export function NowPlaying({ snapshot, actions, shortcuts, startOn, onClose }: NowPlayingProps) {
  const { current, failure } = snapshot;
  const [view, setView] = useState<NowPlayingView>(startOn);
  useScreenView(SCREEN_OF_VIEW[view]);
  if (current === null) return null;
  function backToPlayer(): void {
    setView('player');
  }
  if (view === 'lyrics') {
    return (
      <Dialog title={strings.playback.lyrics.title} onClose={onClose}>
        <LyricsPanel
          track={current}
          positionMs={snapshot.positionMs}
          onSeek={actions.seek}
          onBack={backToPlayer}
        />
      </Dialog>
    );
  }
  if (view === 'queue') {
    return (
      <QueueSheet snapshot={snapshot} actions={actions} onBack={backToPlayer} onClose={onClose} />
    );
  }
  if (view === 'options') {
    return (
      <OptionsSheet snapshot={snapshot} actions={actions} onBack={backToPlayer} onClose={onClose} />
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
      {failure !== null && <FailureNotice failure={failure} onRetry={actions.retry} />}
      <Scrubber
        positionMs={snapshot.positionMs}
        durationMs={snapshot.durationMs}
        onSeek={actions.seek}
      />
      <TransportButtons snapshot={snapshot} actions={actions} />
      <div className="player-modes">
        <ActionButton
          action="player-ui.shuffle.toggle"
          className="chip"
          aria-pressed={snapshot.shuffled}
          onAct={() => {
            actions.toggleShuffle();
          }}
        >
          {strings.playback.shuffle.action}
        </ActionButton>
        <ActionButton
          action="player-ui.repeat.cycle"
          className="chip"
          aria-pressed={snapshot.repeat !== 'off'}
          onAct={() => {
            actions.cycleRepeat();
          }}
        >
          {repeatLabel(snapshot.repeat)}
        </ActionButton>
        <ActionButton
          action="player-ui.lyrics.open"
          className="chip"
          onAct={() => {
            setView('lyrics');
          }}
        >
          {strings.playback.lyrics.title}
        </ActionButton>
        <ActionButton
          action="player-ui.queue.open"
          className="chip"
          onAct={() => {
            setView('queue');
          }}
        >
          {strings.playback.queue.title}
        </ActionButton>
        <ActionButton
          action="player-ui.options.open"
          className="chip"
          onAct={() => {
            setView('options');
          }}
        >
          {strings.playback.options.title}
        </ActionButton>
      </div>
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
        <ActionButton action="player-ui.player.close" className="button" onAct={onClose}>
          {strings.playback.nowPlaying.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
