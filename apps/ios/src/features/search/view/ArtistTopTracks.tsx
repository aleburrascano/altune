import { useState, type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Artwork, Tappable, Text, radius, spacing, formatDuration } from '@shared/ui';
import type { DiscoveryResult } from '@shared/catalog';
import { trackExtras } from '@features/search/core/trackExtras';
import type { ArtistDetailState } from '@features/search/view/useArtistDetailState';
import type { OwnedTrack } from '@features/search/core/ownedTrack';

import { sharedStyles } from '@features/search/view/detailStyles';
import { AsyncListSection, Section } from '@features/search/view/Section';
import { TrackRowsSkeleton } from '@features/search/view/DetailSkeleton';
import { TrackSaveControl } from '@features/search/view/SaveControls';

const TRACK_CAP = 5;

interface TopTracksProps {
  artist: ArtistDetailState;
}
type TopTracksShown = 'capped' | 'all';
type TopTrackRowsProps = TopTracksProps & { shown: TopTracksShown };

interface ArtistTopTrackRowProps {
  track: DiscoveryResult;
  index: number;
  owned: OwnedTrack | null;
  onPress: () => void;
  onQuickSave: () => void;
}

function visibleTopTracks(
  artist: ArtistDetailState,
  shown: TopTracksShown,
): readonly DiscoveryResult[] {
  if (artist.hasSources || shown === 'all') return artist.topTracks;
  return artist.topTracks.slice(0, TRACK_CAP);
}

function showAllAction(artist: ArtistDetailState, shown: TopTracksShown, onShowAll: () => void) {
  if (artist.hasSources || shown === 'all' || artist.topTracks.length <= TRACK_CAP) return {};
  const label = `Show all ${artist.topTracks.length}`;
  return { action: { label, onPress: onShowAll, testID: 'detail-show-all-tracks' } };
}

function topTracksSectionProps(
  artist: ArtistDetailState,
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

function topTracksErrorProps(artist: ArtistDetailState) {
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

function topTracksAsyncProps(artist: ArtistDetailState) {
  return {
    isLoading: artist.isLoadingTracks,
    isError: artist.isErrorTracks,
    isEmpty: artist.topTracks.length === 0,
    skeleton: TopTracksSkeleton,
    error: topTracksErrorProps(artist),
    empty: TOP_TRACKS_EMPTY,
  };
}

function topTrackHandlers(artist: ArtistDetailState, track: DiscoveryResult) {
  return {
    onPress: () => artist.onTrackPress(track),
    onQuickSave: () => artist.onQuickSave(track),
  };
}

interface TopTrackRowArgs {
  artist: ArtistDetailState;
  track: DiscoveryResult;
  index: number;
}

function topTrackRowProps({ artist, track, index }: TopTrackRowArgs) {
  return {
    track,
    index,
    owned: artist.ownedFor(track),
    ...topTrackHandlers(artist, track),
  };
}

function TopTrackRows({ artist, shown }: TopTrackRowsProps): ReactElement[] {
  return visibleTopTracks(artist, shown).map((track, index) => (
    <ArtistTopTrackRow
      key={track.sources[0]?.external_id ?? index}
      {...topTrackRowProps({ artist, track, index })}
    />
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
  track: DiscoveryResult;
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

function TrackIdentity({ track }: TrackResultProps): ReactElement {
  return (
    <>
      <Artwork
        uri={track.image_url}
        size={40}
        radius={radius.sm}
        accessibilityLabel={track.title}
      />
      <TrackTitleLabel title={track.title} />
    </>
  );
}

function TrackDurationLabel({ track }: TrackResultProps): ReactElement | null {
  const seconds = trackExtras(track.extras).durationSeconds;
  if (seconds == null) return null;
  return (
    <Text variant="label" tone="tertiary" style={styles.trackDuration}>
      {formatDuration(seconds)}
    </Text>
  );
}

function trackRowPressableProps(props: ArtistTopTrackRowProps) {
  return {
    action: 'search.detail.artist.top_track',
    testID: `detail-top-track-${props.index}`,
    onPress: props.onPress,
    accessibilityRole: 'button' as const,
    accessibilityLabel: `Play ${props.track.title}`,
  };
}

function pressedTrackRowStyle({ pressed }: PressedState) {
  return [sharedStyles.trackRow, pressed ? sharedStyles.pressed : null];
}

function trackSaveProps(props: ArtistTopTrackRowProps) {
  return {
    testID: `detail-top-track-save-${props.index}`,
    owned: props.owned,
    title: props.track.title,
    identityKey: props.track.identity_key,
    onPress: props.onQuickSave,
  };
}

function ArtistTopTrackRow(props: ArtistTopTrackRowProps): ReactElement {
  return (
    <Tappable {...trackRowPressableProps(props)} style={pressedTrackRowStyle}>
      <TrackRank index={props.index} />
      <TrackIdentity track={props.track} />
      <TrackDurationLabel track={props.track} />
      <TrackSaveControl {...trackSaveProps(props)} />
    </Tappable>
  );
}

const RANK_COLUMN_WIDTH = 14;

const styles = StyleSheet.create({
  rank: { width: RANK_COLUMN_WIDTH, textAlign: 'center' },
  trackDuration: { marginRight: spacing.xs, fontVariant: ['tabular-nums'] },
});
