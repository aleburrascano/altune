import { playableOf } from '@features/search/core/owned';
import type { UnreleasedHit } from '@features/search/core/unreleased';
import {
  detailLine,
  hasManyVersions,
  isSaveCardState,
  unreleasedAsHit,
  unreleasedCardState,
} from '@features/search/core/unreleased';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { SaveAction } from '@features/search/view/hit/SaveAction';
import { VersionsSheet } from '@features/search/view/unreleased/VersionsSheet';
import { useOriginId } from '@features/search/view/useOriginId';
import type { PlaybackControl } from '@features/search/view/usePlayback';
import { usePlayback } from '@features/search/view/usePlayback';
import type { SaveControl } from '@features/search/view/useSaveTrack';
import { saveActionOf, useSaveTrack } from '@features/search/view/useSaveTrack';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { Thumb } from '@shared/ui';
import { useState } from 'react';

const ICON_PX = 16;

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
        className="btn btn-sm btn-primary"
        aria-label={strings.library.track.play.label({ title: track.title })}
        onAct={() => {
          playback.play({ kind: 'library', tracks: [playable] });
        }}
      >
        <Icon name="play" size={ICON_PX} />
        {strings.library.track.play.action}
      </ActionButton>
    );
  }
  if (state === 'genius' && hit.geniusUrl !== null) {
    return (
      <a href={hit.geniusUrl} target="_blank" rel="noreferrer noopener" className="link">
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
  return (
    <SaveAction
      title={track.title}
      state={state}
      busy={saving.isBusy(track)}
      action={saveActionOf(track)}
      large={false}
      primary
      onSave={() => {
        saving.save(track);
      }}
    />
  );
}

type TitleLevel = 'h2' | 'h3';

interface UnreleasedCardWithLevelProps extends UnreleasedCardProps {
  level: TitleLevel;
}

function UnreleasedCard(props: UnreleasedCardWithLevelProps) {
  const { hit, level: Title } = props;
  const [showVersions, setShowVersions] = useState(false);
  return (
    <li className="sx-unrel">
      <Thumb url={hit.coverUrl} label={hit.title} size="head" round="square" />
      <div className="stack sx-unrel-body">
        <Title className="t-strong sx-unrel-title">{hit.title}</Title>
        <p className="hit-line">{detailLine(hit)}</p>
      </div>
      {hit.openUrl !== null && (
        <a href={hit.openUrl} target="_blank" rel="noreferrer noopener" className="link">
          {hit.openHost === null
            ? strings.search.unreleased.openWeb.label({ title: hit.title })
            : strings.search.unreleased.open.label({ title: hit.title, host: hit.openHost })}
        </a>
      )}
      <div className="row">
        {hasManyVersions(hit) && (
          <ActionButton
            action="artist-unreleased.versions.open"
            className="btn btn-sm btn-quiet"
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
  layout?: 'grid' | 'rail';
  titleLevel?: TitleLevel;
}

export function UnreleasedList({
  hits,
  artistName,
  layout = 'grid',
  titleLevel = 'h3',
}: UnreleasedListProps) {
  const saving = useSaveTrack(useOriginId(), 'unreleased');
  const playback = usePlayback();
  return (
    <>
      <ul className={layout === 'rail' ? 'sx-unrel-rail' : 'cards sx-unrels'}>
        {hits.map((hit) => (
          <UnreleasedCard
            key={hit.identityKey}
            hit={hit}
            artistName={hit.artistName ?? artistName}
            saving={saving}
            playback={playback}
            level={titleLevel}
          />
        ))}
      </ul>
      <FailedActionNotices failed={saving.failed} />
      {playback.notice !== null && <p role="status">{playback.notice}</p>}
    </>
  );
}
