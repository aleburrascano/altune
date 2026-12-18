import { hitLine } from '@features/search/core/display';
import { artistFacts } from '@features/search/core/facts';
import type { Hit, HitSource } from '@features/search/core/hit';
import type { ListView } from '@features/search/core/listView';
import { groupView, listViewOf } from '@features/search/core/listView';
import { libraryCountText } from '@features/search/core/owned';
import { artistContentOptions } from '@features/search/core/queries';
import type { ReleaseGroup } from '@features/search/core/releases';
import { releaseSections } from '@features/search/core/releases';
import { detailPath } from '@features/search/core/routes';
import { Bio } from '@features/search/view/detail/Bio';
import { Facts } from '@features/search/view/detail/Facts';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import { LibraryTracksSection } from '@features/search/view/detail/LibraryTracksSection';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { SourceLinks } from '@features/search/view/detail/SourceLinks';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitListSection, ListCaptions } from '@features/search/view/hit/ListSection';
import { HitNotes } from '@features/search/view/hit/Notes';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { ArtistUnreleased } from '@features/search/view/unreleased/Rail';
import {
  subjectOf,
  useDetailSession,
  useDetailSettled,
} from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';
import { useRowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionMessages } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';

interface ArtistBodyProps {
  hit: Hit;
  source: HitSource;
  backTo: string;
}

const RELEASE_TITLES: Record<ReleaseGroup, string> = {
  albums: strings.search.artist.releases.title,
  singles: strings.search.artist.singles.title,
  compilations: strings.search.artist.compilations.title,
};

interface ReleaseSectionsProps {
  view: ListView;
  actions: RowActions;
  onRetry: () => void;
}

function ReleaseSections({ view, actions, onRetry }: ReleaseSectionsProps) {
  if (view.kind !== 'items') {
    return (
      <HitListSection
        title={RELEASE_TITLES.albums}
        view={view}
        emptyText={strings.search.artist.albums.empty}
        shape="cards"
        actions={actions}
        retryAction="artist-detail.list.retry"
        onRetry={onRetry}
      />
    );
  }
  return (
    <>
      {releaseSections(view.items).map((section) => (
        <HitListSection
          key={section.group}
          title={RELEASE_TITLES[section.group]}
          view={groupView(section.items)}
          emptyText={strings.search.artist.albums.empty}
          shape="cards"
          actions={actions}
          retryAction="artist-detail.list.retry"
          onRetry={onRetry}
        />
      ))}
      <ListCaptions view={view} />
    </>
  );
}

function ArtistBody({ hit, source, backTo }: ArtistBodyProps) {
  const { detail } = useSearchPorts();
  const { actions, failed, notice } = useRowActions();
  const content = useQuery(artistContentOptions(detail, source));
  const subject = subjectOf(source);
  useDetailSession(hit.kind, subject);
  useDetailSettled(subject, {
    kind: 'artist_content',
    status: content.status,
    count: (content.data?.topTracks.items.length ?? 0) + (content.data?.albums.items.length ?? 0),
  });
  const owned = libraryCountText(hit);
  function retry(): void {
    void content.refetch();
  }
  return (
    <div className="sx-wrap">
      <DetailHeader
        title={hit.title}
        line={hitLine(hit)}
        imageUrl={hit.imageUrl}
        shape="round"
        backTo={backTo}
      >
        {owned !== null && <OwnLine icon="library" tone="plain" text={owned} />}
        <HitNotes hit={hit} variant="line" withOwned={false} />
        <SourceLinks links={hit.links} />
        <div className="detail-actions">
          <HitControls hit={hit} actions={actions} size="hero" />
        </div>
        <ActionMessages failure={null} notice={notice} />
        <FailedActionNotices failed={failed} />
      </DetailHeader>
      <Facts facts={artistFacts(hit)} />
      <Bio text={hit.details.bio} />
      <HitListSection
        title={strings.search.artist.topTracks.title}
        view={listViewOf({
          status: content.status,
          list: content.data?.topTracks,
          error: content.error,
        })}
        emptyText={strings.search.artist.topTracks.empty}
        actions={actions}
        retryAction="artist-detail.list.retry"
        onRetry={retry}
      />
      <ReleaseSections
        view={listViewOf({
          status: content.status,
          list: content.data?.albums,
          error: content.error,
        })}
        actions={actions}
        onRetry={retry}
      />
      <ArtistUnreleased source={source} artistName={hit.title} artistPath={detailPath(hit)} />
      <LibraryTracksSection by="artist" identityKey={hit.identityKey} />
    </div>
  );
}

export function ArtistScreen() {
  const detail = useDetailHit('artist');
  return (
    <DetailGate detail={detail} retryAction="artist-detail.load.retry">
      {(hit, source, backTo) => <ArtistBody hit={hit} source={source} backTo={backTo} />}
    </DetailGate>
  );
}
