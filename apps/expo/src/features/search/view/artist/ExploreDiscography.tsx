import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { spacing } from '@shared/ui';

import { type ContentFailure } from '@features/search/core/contentStatus';
import type { ArtistViewState } from '@features/search/view/artist/useDetailState';

import { AsyncListSection } from '@features/search/view/Section';
import { AlbumCardsSkeleton } from '@features/search/view/detail/Skeleton';
import { CollapsibleSectionHeader } from '@features/search/view/CollapsibleSectionHeader';
import { DiscographySections } from '@features/search/view/DiscographySections';

function toggleExplore(artist: ArtistViewState) {
  return () => artist.setExploreExpanded((prev) => !prev);
}

function exploreHeaderProps(artist: ArtistViewState) {
  return {
    label: 'Explore Discography',
    expanded: artist.exploreExpanded,
    onToggle: toggleExplore(artist),
    testID: 'detail-explore-discography',
    accessibilityLabel: artist.exploreExpanded
      ? 'Collapse discography'
      : 'Explore full discography',
  };
}

function exploreFailureFor(artist: ArtistViewState): ContentFailure | null {
  return artist.discoveryError ? 'transient' : artist.albumsFailure;
}

function exploreErrorProps(artist: ArtistViewState) {
  return {
    testIDPrefix: 'detail-explore',
    message: "Couldn't load discography.",
    onRetry: () => artist.discoveryRefetch(),
    failure: exploreFailureFor(artist),
  };
}

const EXPLORE_EMPTY = {
  message: 'No additional albums found.',
  variant: 'caption' as const,
  tone: 'tertiary' as const,
};

function exploreAsyncProps(artist: ArtistViewState) {
  return {
    isLoading: artist.discoveryLoading || artist.isLoadingAlbums,
    isError: artist.discoveryError || artist.isErrorAlbums,
    isEmpty: artist.apiAlbumCards.length === 0,
    skeleton: AlbumCardsSkeleton,
    error: exploreErrorProps(artist),
    empty: EXPLORE_EMPTY,
  };
}

interface ExploreArtistProps {
  artist: ArtistViewState;
}

function ExploreBody({ artist }: ExploreArtistProps): ReactElement {
  return (
    <AsyncListSection {...exploreAsyncProps(artist)}>
      <DiscographySections albums={artist.apiAlbumCards} />
    </AsyncListSection>
  );
}

export function ArtistExploreDiscography({ artist }: ExploreArtistProps): ReactElement {
  return (
    <View style={styles.exploreSection}>
      <CollapsibleSectionHeader {...exploreHeaderProps(artist)} />
      {artist.exploreExpanded ? <ExploreBody artist={artist} /> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  exploreSection: { marginTop: spacing.xl },
});
