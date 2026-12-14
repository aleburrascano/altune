import { sourceLabel } from '@features/playback/core/display';
import { SHORTCUT_HELP } from '@features/playback/core/shortcuts';
import type { QueueTrack } from '@features/playback/core/track';
import { FailureNotice, UnavailableNotice } from '@features/playback/view/FailureNotice';
import { LyricsPanel } from '@features/playback/view/LyricsPanel';
import type { PanelCover, PanelTab } from '@features/playback/view/PanelProvider';
import { usePlayerPanel } from '@features/playback/view/PanelProvider';
import { usePlayer, usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import { QueueList } from '@features/playback/view/QueueList';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { useDevicePrefs } from '@shared/devicePrefs';
import { Icon } from '@shared/icons';
import { searchPath } from '@shared/routes';
import { Thumb } from '@shared/ui';
import { useEffect, useId, useRef } from 'react';
import { Link } from 'react-router-dom';

const ICON_PX = 20;

interface ArtistLineProps {
  track: QueueTrack;
}

function ArtistLine({ track }: ArtistLineProps) {
  if (track.trackId === null) return <span className="muted">{track.artist}</span>;
  return <Link to={searchPath(track.artist)}>{track.artist}</Link>;
}

function useEscapeToClose(onClose: () => void, cover: PanelCover) {
  const ref = useRef<HTMLElement>(null);
  const closeRef = useRef(onClose);
  useEffect(() => {
    closeRef.current = onClose;
  }, [onClose]);
  useEffect(() => {
    const panel = ref.current;
    if (panel === null) return undefined;
    const opener = document.activeElement;
    function onKeyDown(event: KeyboardEvent): void {
      if (event.key !== 'Escape') return;
      event.stopPropagation();
      closeRef.current();
    }
    panel.addEventListener('keydown', onKeyDown);
    return () => {
      panel.removeEventListener('keydown', onKeyDown);
      const focusLost = document.activeElement === null || document.activeElement === document.body;
      if (focusLost && opener instanceof HTMLElement && opener.isConnected) opener.focus();
    };
  }, []);
  useEffect(() => {
    const panel = ref.current;
    if (cover === 'none' || panel === null || panel.contains(document.activeElement)) return;
    panel.focus();
  }, [cover]);
  return ref;
}

export function NowPlayingPanel() {
  const panel = usePlayerPanel();
  const { current } = usePlayerSnapshot();
  if (!panel.open || current === null) return null;
  return <OpenPanel current={current} />;
}

interface OpenPanelProps {
  current: QueueTrack;
}

function OpenPanel({ current }: OpenPanelProps) {
  const player = usePlayer();
  const snapshot = usePlayerSnapshot();
  const panel = usePlayerPanel();
  const { shortcuts } = useDevicePrefs();
  const ids = useId();
  const ref = useEscapeToClose(panel.close, panel.cover);
  const { failure } = snapshot;
  const playingFrom = sourceLabel(snapshot.playingFrom);
  const labelId = `${ids}-label`;
  const tabs: readonly { tab: PanelTab; id: string; title: string }[] = [
    { tab: 'queue', id: `${ids}-tab-queue`, title: strings.playback.queue.upNext.title },
    { tab: 'lyrics', id: `${ids}-tab-lyrics`, title: strings.playback.lyrics.title },
  ];
  const bodyId = `${ids}-body`;
  const activeTab = tabs.find(({ tab }) => tab === panel.tab) ?? tabs[0];
  return (
    <aside ref={ref} className="panel" aria-labelledby={labelId} tabIndex={-1}>
      <div className="panel-head">
        <h2 className="kicker" id={labelId}>
          {strings.playback.nowPlaying.title}
        </h2>
        <div className="flex items-center">
          <ActionButton
            action="player-ui.options.open"
            className="icon-btn"
            aria-label={strings.playback.options.title}
            aria-haspopup="dialog"
            onAct={panel.openOptions}
          >
            <Icon name="settings" size={ICON_PX} />
          </ActionButton>
          <ActionButton
            action="player-ui.player.close"
            className="icon-btn"
            aria-label={strings.playback.nowPlaying.close.label}
            onAct={panel.close}
          >
            <Icon name="chevronDown" size={ICON_PX} />
          </ActionButton>
        </div>
      </div>
      <Thumb url={current.artworkUrl} round="square" large />
      <div className="np-meta">
        <h3 className="np-title">{current.title}</h3>
        <ArtistLine track={current} />
        {playingFrom !== null && <p className="muted">{playingFrom}</p>}
      </div>
      {snapshot.currentUnavailable && failure === null && <UnavailableNotice />}
      {failure !== null && <FailureNotice failure={failure} onRetry={player.retry} />}
      <div className="tabs" role="tablist" aria-label={strings.playback.nowPlaying.title}>
        {tabs.map(({ tab, id, title }) => (
          <ActionButton
            key={tab}
            action={tab === 'queue' ? 'player-ui.queue.open' : 'player-ui.lyrics.open'}
            id={id}
            role="tab"
            aria-selected={panel.tab === tab}
            aria-controls={bodyId}
            onAct={() => {
              panel.selectTab(tab);
            }}
          >
            {title}
          </ActionButton>
        ))}
      </div>
      <div id={bodyId} role="tabpanel" aria-labelledby={activeTab?.id}>
        {panel.tab === 'queue' ? (
          <QueueList snapshot={snapshot} actions={player} />
        ) : (
          <LyricsPanel track={current} positionMs={snapshot.positionMs} onSeek={player.seek} />
        )}
      </div>
      <details className="shortcuts">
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
    </aside>
  );
}
