import type { UnreleasedHit } from '@features/search/core/hit';
import { playableOf, saveActionable, saveLabel, saveText } from '@features/search/core/owned';
import {
  detailLine,
  hasManyVersions,
  isSaveCardState,
  unreleasedAsHit,
  unreleasedCardState,
} from '@features/search/core/unreleased';
import { VersionsSheet } from '@features/search/view/unreleased/VersionsSheet';
import { useOriginId } from '@features/search/view/useOriginId';
import type { PlaybackControl } from '@features/search/view/usePlayback';
import { usePlayback } from '@features/search/view/usePlayback';
import type { SaveControl } from '@features/search/view/useSaveTrack';
import { saveActionOf, useSaveTrack } from '@features/search/view/useSaveTrack';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Thumb } from '@shared/ui';
import { useState } from 'react';

interface UnreleasedCardProps {
  hit: UnreleasedHit;
  artistName: string | null;
  saving: SaveControl;
  playback: PlaybackControl;
}

function CardAction({ hit, artistName, saving, playback }: UnreleasedCardProps) {
  const state = unreleasedCardState(hit, artistName);
  const track = unreleasedAsHit(hit, artistName);
  if (state === 'play') {
    const playable = playableOf(track);
    if (playable === null) return null;
    return (
      <ActionButton
        action="artist-unreleased.version.play"
        className="button button-primary"
        aria-label={strings.library.track.play.label({ title: track.title })}
        onAct={() => {
          playback.play({ kind: 'library', tracks: [playable] });
        }}
      >
        {strings.library.track.play.action}
      </ActionButton>
    );
  }
  if (state === 'genius' && hit.geniusUrl !== null) {
    return (
      <a href={hit.geniusUrl} target="_blank" rel="noreferrer noopener" className="result-line">
        {strings.search.unreleased.genius.action({ title: hit.title })}
        {hit.hasMedia === false && (
          <span className="muted">
            {' · '}
            {strings.search.unreleased.noAudio.status}
          </span>
        )}
      </a>
    );
  }
  if (!isSaveCardState(state)) return null;
  const busy = saving.isBusy(track);
  const shown = busy ? 'saving' : state;
  return (
    <ActionButton
      action={saveActionOf(track)}
      className="button button-primary"
      aria-label={saveLabel(shown, track.title)}
      disabled={busy || !saveActionable(state)}
      onGuardedAct={() => {
        saving.save(track);
      }}
    >
      {saveText(shown)}
    </ActionButton>
  );
}

function UnreleasedCard(props: UnreleasedCardProps) {
  const { hit } = props;
  const [showVersions, setShowVersions] = useState(false);
  return (
    <li className="result-row unreleased-row">
      <Thumb url={hit.coverUrl} round="square" />
      <div className="result-main">
        <span className="result-title">{hit.title}</span>
        <p className="muted result-line">{detailLine(hit)}</p>
        {hit.openUrl !== null && (
          <a href={hit.openUrl} target="_blank" rel="noreferrer noopener" className="result-line">
            {hit.openHost === null
              ? strings.search.unreleased.openWeb.label({ title: hit.title })
              : strings.search.unreleased.open.label({ title: hit.title, host: hit.openHost })}
          </a>
        )}
        {hasManyVersions(hit) && (
          <ActionButton
            action="artist-unreleased.versions.open"
            className="button"
            aria-label={strings.search.versions.show.label({
              count: hit.versions.length,
              title: hit.title,
            })}
            onAct={() => {
              setShowVersions(true);
            }}
          >
            {strings.search.versions.count({ count: hit.versions.length })}
          </ActionButton>
        )}
      </div>
      <div className="hit-controls">
        <CardAction {...props} />
      </div>
      {showVersions && (
        <VersionsSheet
          hit={hit}
          onClose={() => {
            setShowVersions(false);
          }}
        />
      )}
    </li>
  );
}

interface UnreleasedListProps {
  hits: readonly UnreleasedHit[];
  artistName: string | null;
}

export function UnreleasedList({ hits, artistName }: UnreleasedListProps) {
  const saving = useSaveTrack(useOriginId());
  const playback = usePlayback();
  return (
    <>
      <ul className="result-list">
        {hits.map((hit) => (
          <UnreleasedCard
            key={hit.identityKey}
            hit={hit}
            artistName={hit.artistName ?? artistName}
            saving={saving}
            playback={playback}
          />
        ))}
      </ul>
      {saving.failure !== null && <p role="alert">{saving.failure}</p>}
      {playback.notice !== null && <p role="status">{playback.notice}</p>}
    </>
  );
}
