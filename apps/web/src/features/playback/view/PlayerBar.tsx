import { rateLabel } from '@features/playback/core/rate';
import { sleepSubtitle } from '@features/playback/core/sleepTimer';
import { FailureNotice, UnavailableNotice } from '@features/playback/view/FailureNotice';
import type { PlayerPanel } from '@features/playback/view/PanelProvider';
import { usePlayerPanel } from '@features/playback/view/PanelProvider';
import { usePlayer, usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import { Scrubber } from '@features/playback/view/Scrubber';
import { TransportButtons } from '@features/playback/view/TransportButtons';
import { useScreenView } from '@features/playback/view/useScreenView';
import { useShortcuts } from '@features/playback/view/useShortcuts';
import { VolumeSlider } from '@features/playback/view/VolumeSlider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { useDevicePrefs } from '@shared/devicePrefs';
import { Icon } from '@shared/icons';
import type { ScreenName } from '@shared/telemetry';
import { Thumb } from '@shared/ui';
import { useCallback } from 'react';

const ICON_PX = 20;
const LOW_VOLUME = 0.4;

function visibleScreen(panel: PlayerPanel): ScreenName | null {
  if (panel.optionsOpen) return 'player_options';
  if (!panel.open) return null;
  return panel.tab === 'queue' ? 'queue' : 'player';
}

export function PlayerBar() {
  const player = usePlayer();
  const snapshot = usePlayerSnapshot();
  const panel = usePlayerPanel();
  const { shortcuts } = useDevicePrefs();
  const toggleQueue = useCallback(() => {
    panel.toggle('queue');
  }, [panel]);
  const showQueue = useCallback(() => {
    panel.show('queue');
  }, [panel]);
  useShortcuts(player, showQueue, shortcuts);
  const queueShown = panel.open && panel.tab === 'queue';
  const lyricsShown = panel.open && panel.tab === 'lyrics';
  const { current, failure } = snapshot;
  useScreenView(current === null ? null : visibleScreen(panel));
  if (current === null) return null;
  const sleepStatus = sleepSubtitle(snapshot.sleepMinutesLeft);
  const sleepSuffix =
    snapshot.sleepMinutesLeft === null ? '' : ` · ${String(snapshot.sleepMinutesLeft)}m`;
  const rateName = `${rateLabel(snapshot.rate)}${sleepSuffix}`;
  const rateAccessibleName = [rateName, strings.playback.options.title, sleepStatus]
    .filter((part) => part !== null)
    .join(', ');
  return (
    <>
      <section aria-label={strings.playback.player.label} className="player">
        <ActionButton
          action={panel.open ? 'player-ui.player.close' : 'player-ui.player.open'}
          className="now"
          aria-expanded={panel.open}
          onAct={() => {
            panel.toggle();
          }}
        >
          <Thumb url={current.artworkUrl} round="square" />
          <span className="now-text">
            <span className="sr-only">{strings.playback.nowPlaying.title}: </span>
            <strong className="ellipsis">{current.title}</strong>
            <span className="ellipsis">{current.artist}</span>
          </span>
        </ActionButton>
        <div className="transport">
          <TransportButtons snapshot={snapshot} actions={player} />
          <Scrubber
            positionMs={snapshot.positionMs}
            durationMs={snapshot.durationMs}
            onSeek={player.seek}
          />
        </div>
        <div className="extras">
          <ActionButton
            action="player-ui.options.open"
            className="rate num"
            aria-haspopup="dialog"
            aria-label={rateAccessibleName}
            onAct={panel.openOptions}
          >
            {rateName}
          </ActionButton>
          <ActionButton
            action={lyricsShown ? 'player-ui.player.close' : 'player-ui.lyrics.open'}
            className="icon-btn"
            aria-label={strings.playback.lyrics.title}
            aria-pressed={lyricsShown}
            onAct={() => {
              panel.toggle('lyrics');
            }}
          >
            <Icon name="lyrics" size={ICON_PX} />
          </ActionButton>
          <ActionButton
            action={queueShown ? 'player-ui.player.close' : 'player-ui.queue.open'}
            className="icon-btn"
            aria-label={strings.playback.queue.title}
            aria-pressed={queueShown}
            onAct={toggleQueue}
          >
            <Icon name="queue" size={ICON_PX} />
          </ActionButton>
          <div className="vol">
            <Icon name={snapshot.volume < LOW_VOLUME ? 'volumeLow' : 'volumeHigh'} size={ICON_PX} />
            <VolumeSlider
              label={strings.playback.volume.title}
              volume={snapshot.volume}
              onVolume={player.setVolume}
            />
          </div>
        </div>
        {snapshot.durationMs > 0 && (
          <progress
            className="mini-progress"
            aria-hidden="true"
            max={snapshot.durationMs}
            value={Math.min(snapshot.positionMs, snapshot.durationMs)}
          />
        )}
        {snapshot.currentUnavailable && failure === null && !panel.open && (
          <div className="player-failure">
            <UnavailableNotice />
          </div>
        )}
        {failure !== null && !panel.open && (
          <div className="player-failure">
            <FailureNotice failure={failure} onRetry={player.retry} />
          </div>
        )}
      </section>
    </>
  );
}
