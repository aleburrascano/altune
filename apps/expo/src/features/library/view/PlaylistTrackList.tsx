import type { ComponentProps, ReactElement } from 'react';
import {
  FlatList,
  StyleSheet,
  View,
  type FlatListProps,
  type ListRenderItem,
  type ListRenderItemInfo,
} from 'react-native';
import { Button, Text, spacing, useWideWebLayout } from '@shared/ui';
import type { TrackRowData } from '@features/library/core/libraryRows';
import { listContent } from '@features/library/view/listContentStyles';
import type { PlaylistDetailModel } from '@features/library/view/playlistDetailTypes';
import { PlaylistHero } from '@features/library/view/PlaylistHero';
import {
  PlaylistTrackRow,
  type PlaylistTrackRowProps,
} from '@features/library/view/PlaylistTrackRow';
import { TrackSelectionOverlay } from '@features/library/view/TrackSelectionOverlay';

type HeroProps = ComponentProps<typeof PlaylistHero>;
type RenameHeroProps = Pick<
  HeroProps,
  'isEditing' | 'editName' | 'onEditNameChange' | 'onStartEditing' | 'onConfirmRename'
>;
type ActionHeroProps = Pick<HeroProps, 'onPlay' | 'onShuffle' | 'onAddTracks'>;

interface TrackListProps {
  model: PlaylistDetailModel;
}

const TRACK_LIST = {
  keyExtractor: (track: TrackRowData): string => track.id,
  showsVerticalScrollIndicator: false,
  contentContainerStyle: listContent.padded,
};

interface EmptyTracksProps {
  onAdd: () => void;
}

function EmptyTracks({ onAdd }: EmptyTracksProps): ReactElement {
  return (
    <View style={styles.emptyTracks}>
      <Text variant="label" tone="secondary">
        No tracks yet
      </Text>
      <Button action="library.playlist.add_tracks" label="Add Tracks" onPress={onAdd} />
    </View>
  );
}

function renameProps(rename: PlaylistDetailModel['rename']): RenameHeroProps {
  return {
    isEditing: rename.isEditing,
    editName: rename.editName,
    onEditNameChange: rename.setEditName,
    onStartEditing: rename.startEditing,
    onConfirmRename: rename.confirmRename,
  };
}

function heroActions(model: PlaylistDetailModel): ActionHeroProps {
  return { onPlay: model.onPlayAll, onShuffle: model.onShuffle, onAddTracks: model.onAddTracks };
}

function PlaylistHeroSection({ model }: TrackListProps): ReactElement {
  const hero: HeroProps = {
    playlist: model.hero,
    ...renameProps(model.rename),
    ...heroActions(model),
  };
  return <PlaylistHero {...hero} />;
}

function trackRowProps(model: PlaylistDetailModel, track: TrackRowData): PlaylistTrackRowProps {
  return {
    track,
    selection: model.selection,
    isPlaying: model.playingTrackId === track.id,
    retry: model.retry,
    onPlay: () => model.onPlayTrack(track.id),
    onOpen: () => model.onOpenTrack(track.id),
    onMore: (anchor) => model.onMoreTrack(track.id, anchor),
  };
}

function renderTrack(model: PlaylistDetailModel): ListRenderItem<TrackRowData> {
  function renderItem({ item }: ListRenderItemInfo<TrackRowData>): ReactElement {
    return <PlaylistTrackRow {...trackRowProps(model, item)} />;
  }
  return renderItem;
}

type ListPropsResult = Omit<FlatListProps<TrackRowData>, 'data'>;

function listProps(model: PlaylistDetailModel): ListPropsResult {
  return {
    ...TRACK_LIST,
    onRefresh: model.onRefresh,
    refreshing: model.refreshing,
    ListEmptyComponent: <EmptyTracks onAdd={model.onAddTracks} />,
    renderItem: renderTrack(model),
  };
}

function PlaylistFlatList({ model }: TrackListProps): ReactElement {
  return <FlatList {...listProps(model)} data={model.rows} />;
}

function PlaylistCompactLayout(props: TrackListProps): ReactElement {
  return (
    <FlatList
      {...listProps(props.model)}
      ListHeaderComponent={<PlaylistHeroSection {...props} />}
      data={props.model.rows}
    />
  );
}

function PlaylistWideHero(props: TrackListProps): ReactElement {
  return (
    <View testID="playlist-wide-hero" style={styles.wideHero}>
      <PlaylistHeroSection {...props} />
    </View>
  );
}

function PlaylistWideTracks(props: TrackListProps): ReactElement {
  return (
    <View testID="playlist-wide-tracks" style={styles.wideTracks}>
      <PlaylistFlatList {...props} />
    </View>
  );
}

function PlaylistWideLayout(props: TrackListProps): ReactElement {
  return (
    <View testID="playlist-wide-layout" style={styles.wideRow}>
      <PlaylistWideHero {...props} />
      <PlaylistWideTracks {...props} />
    </View>
  );
}

export function PlaylistTrackList(props: TrackListProps): ReactElement {
  const isWide = useWideWebLayout();
  return (
    <>
      {isWide ? <PlaylistWideLayout {...props} /> : <PlaylistCompactLayout {...props} />}
      <TrackSelectionOverlay {...props.model.overlay} />
    </>
  );
}

const WIDE_HERO_WIDTH = 320;

const styles = StyleSheet.create({
  emptyTracks: {
    alignItems: 'center',
    gap: spacing.lg,
    paddingTop: spacing['2xl'],
  },
  wideRow: { flexDirection: 'row', flex: 1 },
  wideHero: { width: WIDE_HERO_WIDTH },
  wideTracks: { flex: 1 },
});
