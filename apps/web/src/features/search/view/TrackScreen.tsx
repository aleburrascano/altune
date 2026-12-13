import { hitLine } from '@features/search/core/display';
import type { Enrichment } from '@features/search/core/enrichment';
import { guestsOf, releasedYear } from '@features/search/core/enrichment';
import type { Hit, HitSource } from '@features/search/core/hit';
import type { SaveState } from '@features/search/core/owned';
import { saveStateOf } from '@features/search/core/owned';
import { relatedTracksOptions } from '@features/search/core/queries';
import { featuringPath } from '@features/search/core/routes';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import type { OwnTone } from '@features/search/view/detail/OwnLine';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitListSection } from '@features/search/view/hit/ListSection';
import { listViewOf } from '@features/search/view/listView';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import {
  subjectOf,
  useDetailSession,
  useDetailSettled,
} from '@features/search/view/useDiscoverySignals';
import { useEnrichment } from '@features/search/view/useEnrichment';
import { useRowActions } from '@features/search/view/useRowActions';
import { useWrongAlbum } from '@features/search/view/useWrongAlbum';
import { strings } from '@generated/strings';
import { ActionButton, ActionLink } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { ActionMessages, formatDuration } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';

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

interface Fact {
  readonly label: string;
  readonly value: ReactNode;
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

function factsOf(hit: Hit, enrichment: Enrichment): readonly Fact[] {
  const facts: Fact[] = [];
  const year = releasedYear(hit, enrichment);
  const guests = guestsOf(hit, enrichment);
  if (hit.album !== null) facts.push({ label: strings.search.fact.album.title, value: hit.album });
  if (year !== null) facts.push({ label: strings.search.fact.year.title, value: String(year) });
  if (hit.durationSeconds !== null) {
    facts.push({
      label: strings.search.fact.length.title,
      value: formatDuration(hit.durationSeconds),
    });
  }
  if (hit.genre !== null) facts.push({ label: strings.search.fact.genre.title, value: hit.genre });
  if (guests.length > 0) {
    facts.push({ label: strings.library.featuring.title, value: <FeaturedLinks names={guests} /> });
  }
  return facts;
}

interface TrackBodyProps {
  hit: Hit;
  source: HitSource;
  backTo: string;
}

function TrackBody({ hit, source, backTo }: TrackBodyProps) {
  const { detail } = useSearchPorts();
  const { actions, failure, notice } = useRowActions();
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
        <div className="detail-actions">
          <HitControls hit={hit} actions={actions} size="hero" />
          {hit.album !== null && (
            <ActionButton
              action="artist-detail.wrong-album.report"
              className="btn btn-quiet"
              disabled={wrongAlbum.state !== 'idle'}
              onAct={wrongAlbum.report}
            >
              {wrongAlbum.state === 'reported'
                ? strings.search.wrongAlbum.thanks.status
                : strings.search.wrongAlbum.action}
            </ActionButton>
          )}
        </div>
        <ActionMessages failure={failure} notice={notice} />
        {wrongAlbum.failure !== null && (
          <p role="alert" className="alert">
            {wrongAlbum.failure}
          </p>
        )}
      </DetailHeader>
      {facts.length > 0 && (
        <dl className="facts">
          {facts.map((fact) => (
            <div key={fact.label}>
              <dt>{fact.label}</dt>
              <dd>{fact.value}</dd>
            </div>
          ))}
        </dl>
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
