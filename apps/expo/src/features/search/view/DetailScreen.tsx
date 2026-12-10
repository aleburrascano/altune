import type { ReactElement } from 'react';

import type { DetailHandoff, Navigator, TabRoot } from '@shared/navigation';
import { featuredArtistsFromExtras, withFeaturing } from '@shared/catalog';
import { DetailSubjectProvider } from '@features/search/view/useDetailEntity';
import { useArtistDiscovery } from '@features/search/view/useEntityDiscovery';
import { realPhotoUrl } from '@features/search/core/artistPhoto';
import { useDetailEnrichments } from '@features/search/view/useDetailEnrichments';
import { useResolveMissingSources } from '@features/search/view/useResolveMissingSources';
import { useDetailNavigator, useLateralNav } from '@features/search/view/useDetailNavigation';
import { DetailHandoffProvider } from '@features/search/view/useDetailHandoff';
import { DetailNavigatorProvider } from '@features/search/view/DetailNavigatorProvider';
import { detailRouteFor } from '@features/search/core/detailNavigation';

import { TrackDetailBody } from '@features/search/view/TrackDetailBody';
import { AlbumDetailBody } from '@features/search/view/AlbumDetailBody';
import { ArtistDetailBody } from '@features/search/view/ArtistDetailBody';
import type { DetailChrome } from '@features/search/view/DetailScaffold';
import { secondaryLine } from '@features/search/view/secondaryLine';

interface DetailScreenProps {
  handoff: DetailHandoff;
  tabRoot: TabRoot;
  navigator: Navigator;
}
type ContentProps = Omit<DetailScreenProps, 'navigator'>;

export function DetailScreen({ handoff, tabRoot, navigator }: DetailScreenProps): ReactElement {
  return (
    <DetailNavigatorProvider navigator={navigator}>
      <DetailHandoffProvider value={handoff}>
        <DetailContent handoff={handoff} tabRoot={tabRoot} />
      </DetailHandoffProvider>
    </DetailNavigatorProvider>
  );
}

function DetailContent({ handoff, tabRoot }: ContentProps): ReactElement {
  const navigator = useDetailNavigator();
  const detailRoute = detailRouteFor(tabRoot);
  const rawResult = handoff.tapped;
  const { resolved: entity, isResolving } = useResolveMissingSources(rawResult);
  const lateralNav = useLateralNav(detailRoute);

  const isArtist = entity.kind === 'artist';
  const isLibraryArtist = isArtist && rawResult.sources.length === 0;
  const artistDiscovery = useArtistDiscovery({
    artistName: entity.title,
    enabled: isLibraryArtist && !isResolving && entity.sources.length === 0,
  });
  const enrichments = useDetailEnrichments(entity);

  const searchedPhoto = isLibraryArtist ? artistDiscovery.imageUrl : null;
  const artworkUrl = realPhotoUrl(entity.image_url) ?? searchedPhoto;

  const albumCollaborators = featuredArtistsFromExtras(
    entity.kind === 'album' ? enrichments.deezer?.featured_artists : null,
  );

  const chrome: DetailChrome = {
    title: entity.title,
    artworkUrl,
    secondary: secondaryLine({
      isArtist,
      artist: entity.subtitle,
      credit: entity.subtitle === null ? null : withFeaturing(entity.subtitle, albumCollaborators),
      lateralNav,
    }),
    onBack: () => {
      if (navigator.canGoBack()) {
        navigator.back();
      } else {
        navigator.replace(`/${tabRoot}`);
      }
    },
  };

  const subject = {
    entity,
    mbYear: enrichments.musicbrainz?.year ?? 0,
    deezerFeatured: featuredArtistsFromExtras(enrichments.deezer?.featured_artists),
  };

  return (
    <DetailSubjectProvider value={subject}>
      {entity.kind === 'album' ? (
        <AlbumDetailBody chrome={chrome} detailRoute={detailRoute} />
      ) : null}
      {entity.kind === 'artist' ? (
        <ArtistDetailBody chrome={chrome} detailRoute={detailRoute} />
      ) : null}
      {entity.kind === 'track' ? (
        <TrackDetailBody chrome={chrome} lateralNav={lateralNav} detailRoute={detailRoute} />
      ) : null}
    </DetailSubjectProvider>
  );
}
