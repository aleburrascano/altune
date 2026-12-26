import { hitLine } from '@features/search/core/display';
import { trackFacts } from '@features/search/core/facts';
import type { Hit, HitSource } from '@features/search/core/hit';
import type { SaveState } from '@features/search/core/owned';
import { saveStateOf } from '@features/search/core/owned';
import { featuringPath } from '@features/search/core/routes';
import type { FactRow } from '@features/search/view/detail/FactList';
import { FactList } from '@features/search/view/detail/FactList';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import type { OwnTone } from '@features/search/view/detail/OwnLine';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { SourceLinks } from '@features/search/view/detail/SourceLinks';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import type { WrongAlbumControl } from '@features/search/view/detail/useWrongAlbum';
import { useWrongAlbum } from '@features/search/view/detail/useWrongAlbum';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitNotes } from '@features/search/view/hit/Notes';
import { subjectOf, useDetailSession } from '@features/search/view/useDiscoverySignals';
import { useRowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton, ActionLink } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { ActionMessages } from '@shared/ui';

interface Ownership {
  readonly text: string;
  readonly icon: IconName;
  readonly tone: OwnTone;
}

function ownershipOf(state: SaveState): Ownership {
  switch (state) {
    case 'add':
      return {
        text: strings.search.ownership.add.status,
        icon: 'cloudDownload',
        tone: 'plain',
      };
    case 'saving':
      return {
        text: strings.search.ownership.saving.status,
        icon: 'download',
        tone: 'busy',
      };
    case 'ready':
    case 'unknown':
      return {
        text: strings.search.ownership.ready.status,
        icon: 'checkCircleFilled',
        tone: 'ok',
      };
    case 'failed':
      return {
        text: strings.search.ownership.download.failed,
        icon: 'errorCircle',
        tone: 'bad',
      };
  }
}

interface FeaturedLinksProps {
  names: readonly string[];
}

function FeaturedLinks({ names }: FeaturedLinksProps) {
  return (
    <span>
      {names.map((name, index) => (
        <span key={`${String(index)}:${name}`}>
          {index > 0 && ', '}
          <ActionLink
            action="track-detail.featuring.open"
            to={featuringPath(name)}
            aria-label={strings.search.track.featuring.label({ name })}
          >
            {name}
          </ActionLink>
        </span>
      ))}
    </span>
  );
}

function factsOf(hit: Hit): readonly FactRow[] {
  const guests = hit.featuredArtists;
  const facts = trackFacts(hit);
  if (guests.length === 0) return facts;
  return [
    ...facts,
    {
      label: strings.library.featuring.title,
      value: <FeaturedLinks names={guests.map((guest) => guest.name)} />,
    },
  ];
}

interface TrackBodyProps {
  hit: Hit;
  source: HitSource;
  backTo: string;
}

function TrackBody({ hit, source, backTo }: TrackBodyProps) {
  const { actions, failed, notice } = useRowActions();
  useDetailSession(hit.kind, subjectOf(source));
  const wrongAlbum = useWrongAlbum(hit);
  const facts = factsOf(hit);
  const ownership = ownershipOf(saveStateOf(hit));
  return (
    <div className="sx-wrap">
      <DetailHeader
        title={hit.title}
        line={hitLine(hit, hit.featuredArtists)}
        imageUrl={hit.imageUrl}
        shape="square"
        backTo={backTo}
      >
        <OwnLine icon={ownership.icon} tone={ownership.tone} text={ownership.text} />
        <HitNotes hit={hit} variant="line" />
        <SourceLinks links={hit.links} />
        <div className="detail-actions">
          <HitControls hit={hit} actions={actions} size="hero" />
          {hit.album !== null && (
            <ActionButton
              action="artist-detail.wrong-album.report"
              className="btn btn-quiet"
              disabled={wrongAlbum.state !== 'idle'}
              aria-busy={wrongAlbum.state === 'sending'}
              onAct={wrongAlbum.report}
            >
              {wrongAlbumText(wrongAlbum.state)}
            </ActionButton>
          )}
        </div>
        <ActionMessages failure={null} notice={notice} />
        <FailedActionNotices failed={failed} />
        {wrongAlbum.failure !== null && (
          <p role="alert" className="alert">
            {wrongAlbum.failure}
          </p>
        )}
      </DetailHeader>
      <FactList facts={facts} />
    </div>
  );
}

function wrongAlbumText(state: WrongAlbumControl['state']): string {
  switch (state) {
    case 'idle':
      return strings.search.wrongAlbum.action;
    case 'sending':
      return strings.search.wrongAlbum.sending.status;
    case 'reported':
      return strings.search.wrongAlbum.thanks.status;
  }
}

export function TrackScreen() {
  const detail = useDetailHit('track');
  return (
    <DetailGate detail={detail} retryAction="track-detail.load.retry">
      {(hit, source, backTo) => (
        <TrackBody
          key={`${source.provider}:${source.externalId}`}
          hit={hit}
          source={source}
          backTo={backTo}
        />
      )}
    </DetailGate>
  );
}
