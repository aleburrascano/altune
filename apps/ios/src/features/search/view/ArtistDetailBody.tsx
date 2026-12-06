import { type ReactElement } from 'react';
import { View } from 'react-native';

import { Play } from 'lucide-react-native';

import { Text } from '@shared/ui';

import type { DiscoveryResult } from '@shared/catalog';
import {
  useArtistDetailState,
  type ArtistDetailState,
} from '@features/search/view/useArtistDetailState';
import type { DetailRoute } from '@features/search/core/detailNavigation';

import { DetailFacts } from '@features/search/view/DetailFacts';
import { buildArtistFacts } from '@features/search/core/buildDetailFacts';
import { AsyncListSection, Section } from '@features/search/view/Section';
import { AlbumCardsSkeleton } from '@features/search/view/DetailSkeleton';
import { ArtistExploreDiscography } from '@features/search/view/ArtistExploreDiscography';
import { ArtistTopTracks } from '@features/search/view/ArtistTopTracks';
import { DetailActions } from '@features/search/view/DetailActions';
import { DetailScaffold, type DetailChrome } from '@features/search/view/DetailScaffold';
import { DiscographySections } from '@features/search/view/DiscographySections';
import { ArtistUnreleased } from '@features/search/view/ArtistUnreleased';

interface ArtistDetailBodyProps {
  chrome: DetailChrome;
  picked: DiscoveryResult;
  detailRoute: DetailRoute;
}

interface ArtistStateProps {
  artist: ArtistDetailState;
}

interface ArtistDetailContentProps extends ArtistDetailBodyProps {
  artist: ArtistDetailState;
}

function artistFactsFor(artist: ArtistDetailState) {
  const releases = artist.hasSources ? artist.apiAlbums.length : artist.libraryAlbums.length;
  const inLibrary = artist.owned.playable.length + artist.owned.acquiringCount;
  return buildArtistFacts({ releases, inLibrary });
}

function artistPrimaryAction(artist: ArtistDetailState) {
  return {
    label: artist.playButton.label,
    icon: Play,
    onPress: artist.onPlayOwned,
    disabled: artist.playButton.disabled,
    testID: 'detail-artist-play',
    accessibilityLabel: artist.playButton.label,
  };
}

function scaffoldContentProps(artist: ArtistDetailState) {
  return {
    facts: <DetailFacts facts={artistFactsFor(artist)} testID="detail-artist-facts" />,
    actions: <DetailActions primary={artistPrimaryAction(artist)} />,
  };
}

function ApiDiscographySkeleton(): ReactElement {
  return (
    <View testID="detail-albums-loading">
      <AlbumCardsSkeleton />
    </View>
  );
}

function apiDiscographyErrorProps(artist: ArtistDetailState) {
  return {
    testIDPrefix: 'detail-albums',
    message: "Couldn't load albums.",
    onRetry: () => artist.refetchAlbums(),
    failure: artist.albumsFailure,
  };
}

const API_DISCOGRAPHY_EMPTY = {
  message: 'No albums found.',
  variant: 'body' as const,
  tone: 'tertiary' as const,
};

function apiDiscographyProps(artist: ArtistDetailState) {
  return {
    isLoading: artist.isLoadingAlbums,
    isError: artist.isErrorAlbums,
    isEmpty: artist.apiAlbums.length === 0,
    skeleton: ApiDiscographySkeleton,
    error: apiDiscographyErrorProps(artist),
    empty: API_DISCOGRAPHY_EMPTY,
  };
}

function ApiDiscography({ artist }: ArtistStateProps): ReactElement {
  return (
    <Section label="Discography">
      <AsyncListSection {...apiDiscographyProps(artist)}>
        <DiscographySections albums={artist.apiAlbums} onAlbumPress={artist.onAlbumPress} />
      </AsyncListSection>
    </Section>
  );
}

function LibraryAlbums({ artist }: ArtistStateProps): ReactElement | null {
  if (artist.hasSources || artist.libraryAlbums.length === 0) return null;
  return (
    <Section label="Your albums">
      <DiscographySections albums={artist.libraryAlbums} onAlbumPress={artist.onAlbumPress} />
    </Section>
  );
}

function ArtistDiscography({ artist }: ArtistStateProps): ReactElement {
  return artist.hasSources ? (
    <ApiDiscography artist={artist} />
  ) : (
    <ArtistExploreDiscography artist={artist} />
  );
}

function IncompleteLibraryNotice({ artist }: ArtistStateProps): ReactElement | null {
  if (artist.hasSources || artist.libraryTracksComplete) return null;
  return (
    <Text variant="body" tone="tertiary" testID="detail-library-tracks-incomplete">
      Some of your tracks may be missing from this list.
    </Text>
  );
}

function ArtistDetailContentBody(props: ArtistDetailContentProps) {
  return (
    <>
      <ArtistTopTracks artist={props.artist} />
      <IncompleteLibraryNotice artist={props.artist} />
      <LibraryAlbums artist={props.artist} />
      <ArtistDiscography artist={props.artist} />
      <ArtistUnreleased artist={props.picked} detailRoute={props.detailRoute} />
    </>
  );
}

function ArtistDetailContent(props: ArtistDetailContentProps): ReactElement {
  return (
    <View testID="detail-artist-content">
      <ArtistDetailContentBody {...props} />
    </View>
  );
}

export function ArtistDetailBody(props: ArtistDetailBodyProps): ReactElement {
  const artist = useArtistDetailState(props.picked, props.detailRoute);
  return (
    <DetailScaffold {...props.chrome} {...scaffoldContentProps(artist)}>
      <ArtistDetailContent {...props} artist={artist} />
    </DetailScaffold>
  );
}
