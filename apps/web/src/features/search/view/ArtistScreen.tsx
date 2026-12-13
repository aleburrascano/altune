import { hitLine } from '@features/search/core/display';
import type { Hit, HitSource } from '@features/search/core/hit';
import { libraryCountText } from '@features/search/core/owned';
import { artistContentOptions } from '@features/search/core/queries';
import type { ReleaseGroup } from '@features/search/core/releases';
import { releaseSections } from '@features/search/core/releases';
import { detailPath } from '@features/search/core/routes';
import { DetailGate } from '@features/search/view/detail/Gate';
import { DetailHeader } from '@features/search/view/detail/Header';
import { OwnLine } from '@features/search/view/detail/OwnLine';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitListSection } from '@features/search/view/hit/ListSection';
import { LibraryTracksSection } from '@features/search/view/LibraryTracksSection';
import type { ListView } from '@features/search/view/listView';
import { listViewOf } from '@features/search/view/listView';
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
  albums: strings.library.chip.albums.title,
  singles: strings.search.artist.singles.title,
  compilations: strings.search.artist.compilations.title,
};

interface ReleaseSectionsProps {
  view: ListView;
  actions: RowActions;
  onRetry: () => void;
}

function ReleaseSections({ view, actions, onRetry }: ReleaseSectionsProps) {
  const groups = view.kind === 'items' ? releaseSections(view.items) : null;
  if (groups === null) {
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
  return groups.map((section) => (
    <HitListSection
      key={section.group}
      title={RELEASE_TITLES[section.group]}
      view={{ kind: 'items', items: section.items }}
      emptyText={strings.search.artist.albums.empty}
      shape="cards"
      actions={actions}
      retryAction="artist-detail.list.retry"
      onRetry={onRetry}
    />
  ));
}

function ArtistBody({ hit, source, backTo }: ArtistBodyProps) {
  const { detail } = useSearchPorts();
  const { actions, failure, notice } = useRowActions();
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
        <div className="detail-actions">
          <HitControls hit={hit} actions={actions} size="hero" />
        </div>
        <ActionMessages failure={failure} notice={notice} />
      </DetailHeader>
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
