import { type ReactElement, type ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';
import { asyncView, AsyncSection, Text, spacing } from '@shared/ui';
import type { AlbumViewState } from '@features/search/view/album/useDetailState';

import { AlbumMoreTracks } from '@features/search/view/album/MoreTracks';
import { AlbumTrackRow } from '@features/search/view/album/TrackRow';
import { TrackRowsSkeleton } from '@features/search/view/detail/Skeleton';
import { Section, SectionError } from '@features/search/view/Section';

interface TracksSectionProps {
  children: ReactNode;
}

interface AlbumStateProps {
  album: AlbumViewState;
}

function TracksSection({ children }: TracksSectionProps): ReactElement {
  return <Section label="Tracks">{children}</Section>;
}

function TracksSkeleton(): ReactElement {
  return (
    <TracksSection>
      <TrackRowsSkeleton testID="detail-tracklist-loading" />
    </TracksSection>
  );
}

function tracksErrorProps(album: AlbumViewState) {
  return {
    testIDPrefix: 'detail-tracklist',
    message: "Couldn't load tracks.",
    onRetry: () => album.refetch(),
    failure: album.failure,
  };
}

function TracksError({ album }: AlbumStateProps): ReactElement {
  return (
    <TracksSection>
      <SectionError {...tracksErrorProps(album)} />
    </TracksSection>
  );
}

function EmptyPlaceholder(): ReactElement {
  return (
    <View testID="detail-tracklist-empty" style={styles.placeholder}>
      <Text variant="body" tone="tertiary">
        No tracks found.
      </Text>
    </View>
  );
}

function TracksEmpty(): ReactElement {
  return (
    <TracksSection>
      <EmptyPlaceholder />
    </TracksSection>
  );
}

function albumTrackRows(album: AlbumViewState): ReactElement[] {
  return album.trackRows.map((row) => <AlbumTrackRow key={row.key} row={row} />);
}

function TrackRows({ album }: AlbumStateProps): ReactElement {
  return <TracksSection>{albumTrackRows(album)}</TracksSection>;
}

function moreFromAlbumVisibility(album: AlbumViewState) {
  return {
    rows: album.moreTrackRows,
    expanded: album.moreExpanded,
    onToggle: () => album.setMoreExpanded((prev) => !prev),
  };
}

function moreFromAlbumSaveState(album: AlbumViewState) {
  return { savingAll: album.savingAll, onSaveAll: album.onSaveAll, lastBatch: album.lastBatch };
}

function moreFromAlbumProps(album: AlbumViewState) {
  return {
    ...moreFromAlbumVisibility(album),
    ...moreFromAlbumSaveState(album),
    failure: album.discoveryFailure,
    onRetry: album.discoveryRefetch,
  };
}

function MoreFromAlbum({ album }: AlbumStateProps): ReactElement | null {
  if (album.hasSources) return null;
  return <AlbumMoreTracks {...moreFromAlbumProps(album)} />;
}

function TrackListContent({ album }: AlbumStateProps): ReactElement {
  return (
    <View testID="detail-tracklist">
      <TrackRows album={album} />
      <MoreFromAlbum album={album} />
    </View>
  );
}

function trackListAsyncProps(album: AlbumViewState) {
  return {
    view: tracksAsyncView(album),
    skeleton: TracksSkeleton,
    error: () => <TracksError album={album} />,
    empty: TracksEmpty,
  };
}

function tracksAsyncView(album: AlbumViewState) {
  return asyncView({
    isLoading: album.isLoading,
    isError: album.isError,
    isEmpty: album.trackRows.length === 0 && !album.moreExpanded && !album.discoveryError,
  });
}

export function AlbumTrackList({ album }: AlbumStateProps): ReactElement {
  return (
    <AsyncSection {...trackListAsyncProps(album)}>
      <TrackListContent album={album} />
    </AsyncSection>
  );
}

const styles = StyleSheet.create({
  placeholder: { alignItems: 'center', paddingVertical: spacing.lg },
});
