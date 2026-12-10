import { useState } from 'react';
import type { UnreleasedHit } from '@features/search/core/hit';
import { playableOf, saveActionable, saveLabel, saveText } from '@features/search/core/owned';
import {
  detailLine,
  hasManyVersions,
  isSaveCardState,
  unreleasedAsHit,
  unreleasedCardState,
} from '@features/search/core/unreleased';
import { usePlayback } from '@features/search/view/usePlayback';
import { useSaveTrack } from '@features/search/view/useSaveTrack';
import { useOriginId } from '@features/search/view/useOriginId';
import type { SaveControl } from '@features/search/view/useSaveTrack';
import type { PlaybackControl } from '@features/search/view/usePlayback';
import { VersionsSheet } from '@features/search/view/unreleased/VersionsSheet';
import { Thumb, countLabel } from '@shared/ui';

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
      <button
        type="button"
        className="button button-primary"
        aria-label={`Play ${track.title}`}
        onClick={() => {
          playback.play({ kind: 'library', tracks: [playable] });
        }}
      >
        Play
      </button>
    );
  }
  if (state === 'genius' && hit.geniusUrl !== null) {
    return (
      <a href={hit.geniusUrl} target="_blank" rel="noreferrer noopener" className="result-line">
        {`Open ${hit.title} on Genius`}
        {hit.hasMedia === false && <span className="muted"> · no audio found</span>}
      </a>
    );
  }
  if (!isSaveCardState(state)) return null;
  const busy = saving.isBusy(track);
  const shown = busy ? 'saving' : state;
  return (
    <button
      type="button"
      className="button button-primary"
      aria-label={saveLabel(shown, track.title)}
      disabled={busy || !saveActionable(state)}
      onClick={() => {
        saving.save(track);
      }}
    >
      {saveText(shown)}
    </button>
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
            {`Open ${hit.title} on ${hit.openHost ?? 'the web'}`}
          </a>
        )}
        {hasManyVersions(hit) && (
          <button
            type="button"
            className="button"
            aria-label={`Show ${countLabel(hit.versions.length, 'version')} of ${hit.title}`}
            onClick={() => {
              setShowVersions(true);
            }}
          >
            {countLabel(hit.versions.length, 'version')}
          </button>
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
