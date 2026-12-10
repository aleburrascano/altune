import { useState, type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Artwork, Tappable, Text, radius, spacing, formatDuration } from '@shared/ui';
import type { TrackRowModel } from '@features/search/core/detailRows';
import type { ArtistViewState } from '@features/search/view/artist/useDetailState';

import { sharedStyles } from '@features/search/view/detailStyles';
import { AsyncListSection, Section } from '@features/search/view/Section';
import { TrackRowsSkeleton } from '@features/search/view/detail/Skeleton';
import { TrackSaveControl } from '@features/search/view/SaveControls';

const TRACK_CAP = 5;

interface TopTracksProps {
  artist: ArtistViewState;
}
type TopTracksShown = 'capped' | 'all';
type TopTrackRowsProps = TopTracksProps & { shown: TopTracksShown };

interface ArtistTopTrackRowProps {
  row: TrackRowModel;
}

function visibleTopTracks(
  artist: ArtistViewState,
  shown: TopTracksShown,
): readonly TrackRowModel[] {
  if (artist.hasSources || shown === 'all') return artist.topTrackRows;
  return artist.topTrackRows.slice(0, TRACK_CAP);
}

function showAllAction(artist: ArtistViewState, shown: TopTracksShown, onShowAll: () => void) {
  if (artist.hasSources || shown === 'all' || artist.topTrackRows.length <= TRACK_CAP) return {};
  const label = `Show all ${artist.topTrackRows.length}`;
  return { action: { label, onPress: onShowAll, testID: 'detail-show-all-tracks' } };
}

function topTracksSectionProps(
  artist: ArtistViewState,
  shown: TopTracksShown,
  onShowAll: () => void,
) {
  return {
    label: artist.hasSources ? 'Popular tracks' : 'Your tracks',
    ...showAllAction(artist, shown, onShowAll),
  };
}

function TopTracksSkeleton(): ReactElement {
  return <TrackRowsSkeleton testID="detail-top-tracks-loading" count={5} />;
}

function topTracksErrorProps(artist: ArtistViewState) {
  return {
    testIDPrefix: 'detail-top-tracks',
    message: "Couldn't load tracks.",
    onRetry: () => artist.refetchTracks(),
    failure: artist.tracksFailure,
  };
}

const TOP_TRACKS_EMPTY = {
  message: 'No tracks found.',
  variant: 'body' as const,
  tone: 'tertiary' as const,
};

function topTracksAsyncProps(artist: ArtistViewState) {
  return {
    isLoading: artist.isLoadingTracks,
    isError: artist.isErrorTracks,
    isEmpty: artist.topTrackRows.length === 0,
    skeleton: TopTracksSkeleton,
    error: topTracksErrorProps(artist),
    empty: TOP_TRACKS_EMPTY,
  };
}

function TopTrackRows({ artist, shown }: TopTrackRowsProps): ReactElement[] {
  return visibleTopTracks(artist, shown).map((row) => (
    <ArtistTopTrackRow key={row.key} row={row} />
  ));
}

function TopTracksAsyncList(props: TopTrackRowsProps): ReactElement {
  return (
    <AsyncListSection {...topTracksAsyncProps(props.artist)}>
      <TopTrackRows {...props} />
    </AsyncListSection>
  );
}

export function ArtistTopTracks({ artist }: TopTracksProps): ReactElement {
  const [shown, setShown] = useState<TopTracksShown>('capped');
  function onShowAll() {
    setShown('all');
  }
  return (
    <Section {...topTracksSectionProps(artist, shown, onShowAll)}>
      <TopTracksAsyncList artist={artist} shown={shown} />
    </Section>
  );
}

interface TrackRankProps {
  index: number;
}

interface TrackTitleLabelProps {
  title: string;
}

interface TrackResultProps {
  row: TrackRowModel;
}

interface PressedState {
  pressed: boolean;
}

function TrackRank({ index }: TrackRankProps): ReactElement {
  return (
    <Text variant="label" tone="tertiary" style={styles.rank}>
      {index + 1}
    </Text>
  );
}

function TrackTitleLabel({ title }: TrackTitleLabelProps): ReactElement {
  return (
    <View style={sharedStyles.trackInfo}>
      <Text variant="body" numberOfLines={1}>
        {title}
      </Text>
    </View>
  );
}

function TrackIdentity({ row }: TrackResultProps): ReactElement {
  return (
    <>
      <Artwork uri={row.imageUrl} size={40} radius={radius.sm} accessibilityLabel={row.title} />
      <TrackTitleLabel title={row.title} />
    </>
  );
}

function TrackDurationLabel({ row }: TrackResultProps): ReactElement | null {
  const seconds = row.durationSeconds;
  if (seconds == null) return null;
  return (
    <Text variant="label" tone="tertiary" style={styles.trackDuration}>
      {formatDuration(seconds)}
    </Text>
  );
}

function trackRowPressableProps({ row }: ArtistTopTrackRowProps) {
  return {
    action: 'search.detail.artist.top_track',
    testID: `detail-top-track-${row.index}`,
    onPress: row.onPress,
    accessibilityRole: 'button' as const,
    accessibilityLabel: `Play ${row.title}`,
  };
}

function pressedTrackRowStyle({ pressed }: PressedState) {
  return [sharedStyles.trackRow, pressed ? sharedStyles.pressed : null];
}

function trackSaveProps({ row }: ArtistTopTrackRowProps) {
  return {
    testID: `detail-top-track-save-${row.index}`,
    owned: row.owned,
    title: row.title,
    identityKey: row.identityKey,
    onPress: row.onQuickSave,
  };
}

function ArtistTopTrackRow(props: ArtistTopTrackRowProps): ReactElement {
  return (
    <Tappable {...trackRowPressableProps(props)} style={pressedTrackRowStyle}>
      <TrackRank index={props.row.index} />
      <TrackIdentity row={props.row} />
      <TrackDurationLabel row={props.row} />
      <TrackSaveControl {...trackSaveProps(props)} />
    </Tappable>
  );
}

const RANK_COLUMN_WIDTH = 14;

const styles = StyleSheet.create({
  rank: { width: RANK_COLUMN_WIDTH, textAlign: 'center' },
  trackDuration: { marginRight: spacing.xs, fontVariant: ['tabular-nums'] },
});
