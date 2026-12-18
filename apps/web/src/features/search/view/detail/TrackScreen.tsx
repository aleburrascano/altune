import { hitLine } from '@features/search/core/display';
import type { Enrichment } from '@features/search/core/enrichment';
import { guestsOf } from '@features/search/core/enrichment';
import { detailsDegraded, trackFacts } from '@features/search/core/facts';
import type { Hit, HitSource } from '@features/search/core/hit';
import { listViewOf } from '@features/search/core/listView';
import type { SaveState } from '@features/search/core/owned';
import { saveStateOf } from '@features/search/core/owned';
import { relatedTracksOptions } from '@features/search/core/queries';
import { featuringPath } from '@features/search/core/routes';
import type { FactRow } from '@features/search/view/detail/Facts';
import { Facts } from '@features/search/view/detail/Facts';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import type { OwnTone } from '@features/search/view/detail/OwnLine';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { SourceLinks } from '@features/search/view/detail/SourceLinks';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { useEnrichment } from '@features/search/view/detail/useEnrichment';
import type { WrongAlbumControl } from '@features/search/view/detail/useWrongAlbum';
import { useWrongAlbum } from '@features/search/view/detail/useWrongAlbum';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitListSection } from '@features/search/view/hit/ListSection';
import { HitNotes } from '@features/search/view/hit/Notes';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import {
  subjectOf,
  useDetailSession,
  useDetailSettled,
} from '@features/search/view/useDiscoverySignals';
import { useRowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton, ActionLink } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { ActionMessages } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';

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

function factsOf(hit: Hit, enrichment: Enrichment): readonly FactRow[] {
  const guests = guestsOf(hit, enrichment);
  const facts = trackFacts(hit, enrichment);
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
  const { detail } = useSearchPorts();
  const { actions, failed, notice } = useRowActions();
  const subject = subjectOf(source);
  useDetailSession(hit.kind, subject);
  const related = useQuery(relatedTracksOptions(detail, source));
  useDetailSettled(subject, {
    kind: 'related_tracks',
    status: related.status,
    count: related.data?.items.length ?? 0,
  });
  const enrichment = useEnrichment(hit);
  const wrongAlbum = useWrongAlbum(hit);
  const facts = factsOf(hit, enrichment);
  const ownership = ownershipOf(saveStateOf(hit));
  return (
    <div className="sx-wrap">
      <DetailHeader
        title={hit.title}
        line={hitLine(hit, guestsOf(hit, enrichment))}
        imageUrl={hit.imageUrl}
        shape="square"
        backTo={backTo}
      >
        <OwnLine icon={ownership.icon} tone={ownership.tone} text={ownership.text} />
        <HitNotes hit={hit} variant="line" withOwned={false} />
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
      <Facts facts={facts} />
      {detailsDegraded(enrichment) && (
        <p role="status" className="muted">
          {strings.search.enrichment.degraded.status}
        </p>
      )}
      <HitListSection
        title={strings.search.track.related.title}
        view={listViewOf({ status: related.status, list: related.data, error: related.error })}
        emptyText={strings.search.track.related.empty}
        actions={actions}
        retryAction="track-detail.list.retry"
        onRetry={() => {
          void related.refetch();
        }}
      />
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
