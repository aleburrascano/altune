import type {
  ArtistPage,
  ArtistSection,
  ArtistSectionKind,
} from '@features/search/core/artistPage';
import { sectionTitle, shownCount } from '@features/search/core/artistPage';
import { hitLine } from '@features/search/core/display';
import { artistPageFacts } from '@features/search/core/facts';
import type { Hit, HitSource } from '@features/search/core/hit';
import type { ItemsView, ListView } from '@features/search/core/listView';
import { listViewOf } from '@features/search/core/listView';
import { libraryCountText } from '@features/search/core/owned';
import { artistPageOptions } from '@features/search/core/queries';
import { detailPath } from '@features/search/core/routes';
import { Bio } from '@features/search/view/detail/Bio';
import { FactList } from '@features/search/view/detail/FactList';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import { LibraryTracksSection } from '@features/search/view/detail/LibraryTracksSection';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { SourceLinks } from '@features/search/view/detail/SourceLinks';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitListSection } from '@features/search/view/hit/ListSection';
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

const RELEASE_KINDS: readonly ArtistSectionKind[] = [
  'albums',
  'eps',
  'singles',
  'live',
  'compilations',
];

const NOTHING: ListView = { kind: 'empty', why: null };

function sectionView(section: ArtistSection): ItemsView {
  return { kind: 'items', items: section.items, partial: section.partial, provider: null };
}

interface SectionsProps {
  page: ArtistPage;
  actions: RowActions;
  onRetry: () => void;
}

function ArtistSections({ page, actions, onRetry }: SectionsProps) {
  const top = page.sections.filter((section) => section.kind === 'top_songs');
  const releases = page.sections.filter((section) => RELEASE_KINDS.includes(section.kind));
  const appears = page.sections.filter((section) => section.kind === 'appears_on');
  const fans = page.sections.filter((section) => section.kind === 'fans_also_like');
  function shown(section: ArtistSection) {
    return (
      <HitListSection
        key={section.kind}
        title={sectionTitle(section.kind)}
        view={sectionView(section)}
        emptyText={strings.search.artist.albums.empty}
        shape={section.kind === 'top_songs' ? 'rows' : 'cards'}
        actions={actions}
        retryAction="artist-detail.list.retry"
        onRetry={onRetry}
      />
    );
  }
  return (
    <>
      {top.length === 0 ? (
        <HitListSection
          title={strings.search.artist.topTracks.title}
          view={NOTHING}
          emptyText={strings.search.artist.topTracks.empty}
          actions={actions}
          retryAction="artist-detail.list.retry"
          onRetry={onRetry}
        />
      ) : (
        top.map(shown)
      )}
      {releases.length === 0 ? (
        <HitListSection
          title={strings.search.artist.releases.title}
          view={NOTHING}
          emptyText={strings.search.artist.albums.empty}
          actions={actions}
          retryAction="artist-detail.list.retry"
          onRetry={onRetry}
        />
      ) : (
        releases.map(shown)
      )}
      {appears.map(shown)}
      {fans.map(shown)}
    </>
  );
}

function ArtistBody({ hit, source, backTo }: ArtistBodyProps) {
  const { detail } = useSearchPorts();
  const { actions, failed, notice } = useRowActions();
  const content = useQuery(artistPageOptions(detail, source));
  const page = content.data;
  const subject = subjectOf(source);
  useDetailSession(hit.kind, subject);
  useDetailSettled(subject, {
    kind: 'artist_content',
    status: content.status,
    count: page === undefined ? 0 : shownCount(page),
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
        imageUrl={page?.about.imageUrl ?? hit.imageUrl}
        shape="round"
        backTo={backTo}
      >
        {owned !== null && <OwnLine icon="library" tone="plain" text={owned} />}
        {page !== undefined && page.about.audience !== null && (
          <p className="caption">{page.about.audience}</p>
        )}
        <HitNotes hit={hit} variant="line" />
        <SourceLinks links={hit.links} />
        <div className="detail-actions">
          <HitControls hit={hit} actions={actions} size="hero" />
        </div>
        <ActionMessages failure={null} notice={notice} />
        <FailedActionNotices failed={failed} />
      </DetailHeader>
      {page === undefined ? (
        <HitListSection
          title={strings.search.artist.topTracks.title}
          view={listViewOf({ status: content.status, list: undefined, error: content.error })}
          emptyText={strings.search.artist.topTracks.empty}
          actions={actions}
          retryAction="artist-detail.list.retry"
          onRetry={retry}
        />
      ) : (
        <>
          <FactList facts={artistPageFacts(page.about)} />
          <Bio text={page.about.description} />
          <ArtistSections page={page} actions={actions} onRetry={retry} />
        </>
      )}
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
