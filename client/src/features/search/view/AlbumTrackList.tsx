import { type ReactElement, type ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';
import type { DiscoveryResult } from '@shared/catalog';
import { asyncView, AsyncSection, Text, spacing } from '@shared/ui';
import type { AlbumDetailState } from '@features/search/view/useAlbumDetailState';

import { trackSubtitleWithFeaturing } from '@features/search/core/formatters';
import { AlbumMoreTracks } from '@features/search/view/AlbumMoreTracks';
import { AlbumTrackRow } from '@features/search/view/AlbumTrackRow';
import { TrackRowsSkeleton } from '@features/search/view/DetailSkeleton';
import { Section, SectionError } from '@features/search/view/Section';

interface TracksSectionProps {
  children: ReactNode;
}

interface AlbumStateProps {
  album: AlbumDetailState;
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

function tracksErrorProps(album: AlbumDetailState) {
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

function albumTrackRowMeta(album: AlbumDetailState, track: DiscoveryResult) {
  return {
    subtitle: trackSubtitleWithFeaturing(track),
    owned: album.ownedFor(track),
    savingInBatch: album.isSavingInBatch(track),
  };
}

function albumTrackRowProps(album: AlbumDetailState, track: DiscoveryResult, index: number) {
  return {
    track,
    index,
    ...albumTrackRowMeta(album, track),
    onPress: () => album.onTrackPress(track),
    onQuickSave: () => album.onQuickSave(track),
  };
}

function albumTrackRows(album: AlbumDetailState): ReactElement[] {
  return album.tracks.map((track, index) => (
    <AlbumTrackRow
      key={track.sources[0]?.external_id ?? `local-${index}`}
      {...albumTrackRowProps(album, track, index)}
    />
  ));
}

function TrackRows({ album }: AlbumStateProps): ReactElement {
  return <TracksSection>{albumTrackRows(album)}</TracksSection>;
}

function moreFromAlbumVisibility(album: AlbumDetailState) {
  return {
    tracks: album.moreTracks,
    baseIndex: album.tracks.length,
    expanded: album.moreExpanded,
    onToggle: () => album.setMoreExpanded((prev) => !prev),
  };
}

function moreFromAlbumSaveState(album: AlbumDetailState) {
  return { savingAll: album.savingAll, onSaveAll: album.onSaveAll, lastBatch: album.lastBatch };
}

function moreFromAlbumRowActions(album: AlbumDetailState) {
  return {
    ownedFor: album.ownedFor,
    isSavingInBatch: album.isSavingInBatch,
    onTrackPress: album.onTrackPress,
    onQuickSave: album.onQuickSave,
  };
}

function moreFromAlbumProps(album: AlbumDetailState) {
  return {
    ...moreFromAlbumVisibility(album),
    ...moreFromAlbumSaveState(album),
    rowActions: moreFromAlbumRowActions(album),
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

function trackListAsyncProps(album: AlbumDetailState) {
  return {
    view: tracksAsyncView(album),
    skeleton: TracksSkeleton,
    error: () => <TracksError album={album} />,
    empty: TracksEmpty,
  };
}

function tracksAsyncView(album: AlbumDetailState) {
  return asyncView({
    isLoading: album.isLoading,
    isError: album.isError,
    isEmpty: album.tracks.length === 0 && !album.moreExpanded && !album.discoveryError,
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
