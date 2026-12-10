import { useQueuePlayback, useQueueStore } from '@features/playback/view/queue/usePlayerQueue';
import { useState, type ReactElement } from 'react';
import { FlatList, type ListRenderItemInfo, StyleSheet, View } from 'react-native';
import { Play } from 'lucide-react-native';

import {
  countLabel,
  useDialogs,
  ActionSheet,
  type ActionSheetOption,
  Artwork,
  Tappable,
  Text,
  useTheme,
  halved,
  fontFamily,
  radius,
  spacing,
} from '@shared/ui';
import { withFeaturing } from '@shared/catalog';
import { usePlayback } from '@features/playback/view/usePlayback';
import {
  buildUpNextItems,
  formatSeconds,
  queueMenuOptions,
  queueSourceLabel,
  type QueueItem,
} from '@features/playback/core/upNextQueue';
import {
  SheetHeader,
  SheetHeaderCenter,
  SheetHeaderTrailing,
  SheetScreen,
} from '@features/playback/view/SheetHeader';
import { usePlayerNavigation } from '@features/playback/view/PlayerProvider';
import { QueueRow } from '@features/playback/view/queue/Row';

const PLAY_BADGE_SIZE = 16;
const SECTION_LABEL_LETTER_SPACING = 0.5;

export function QueueSheet(): ReactElement {
  const theme = useTheme();
  const { confirmDestructive } = useDialogs();
  const navigation = usePlayerNavigation();
  const tracks = useQueueStore((s) => s.tracks);
  const playOrder = useQueueStore((s) => s.playOrder);
  const currentIndex = useQueueStore((s) => s.currentIndex);
  const source = useQueueStore((s) => s.source);
  const { skipToIndex, removeFromQueue, moveQueueItem, clearUpcoming } = useQueuePlayback(
    usePlayback(),
  );
  const [menuItem, setMenuItem] = useState<QueueItem | null>(null);

  const sourceLabel = queueSourceLabel(source);

  const currentTrackData = tracks[playOrder[currentIndex] ?? -1] ?? null;

  const upNextItems = buildUpNextItems(tracks, playOrder, currentIndex);

  function handleClear() {
    confirmDestructive({
      title: 'Clear Queue',
      message: 'Remove all upcoming tracks?',
      confirmLabel: 'Clear',
      onConfirm: clearUpcoming,
    });
  }

  function renderUpNextItem({ item }: ListRenderItemInfo<QueueItem>): ReactElement {
    return (
      <QueueRow
        item={item}
        onSkip={skipToIndex}
        onRemove={removeFromQueue}
        onOpenMenu={setMenuItem}
      />
    );
  }

  return (
    <SheetScreen>
      <SheetHeader onClose={() => navigation.close()} closeLabel="Close queue">
        <SheetHeaderCenter>
          <Text variant="title">Up Next</Text>
          <Text variant="caption" tone="secondary">
            {sourceLabel}
          </Text>
        </SheetHeaderCenter>
        <SheetHeaderTrailing>
          {upNextItems.length > 0 ? (
            <Tappable
              action="playback.queue.clear"
              onPress={handleClear}
              hitSlop={8}
              accessibilityRole="button"
              accessibilityLabel="Clear queue"
            >
              <Text variant="caption" style={{ color: theme.color.danger }}>
                Clear
              </Text>
            </Tappable>
          ) : null}
        </SheetHeaderTrailing>
      </SheetHeader>

      {currentTrackData ? (
        <View style={[styles.nowPlaying, { backgroundColor: theme.color.surface1 }]}>
          <View style={styles.nowPlayingContent}>
            <View style={styles.artworkWrap}>
              <Artwork uri={currentTrackData.artworkUrl} size={48} radius={radius.sm} />
              <View style={[styles.playBadge, { backgroundColor: theme.color.accent }]}>
                <Play size={8} color={theme.color.onAccent} fill={theme.color.onAccent} />
              </View>
            </View>
            <View style={styles.nowPlayingInfo}>
              <Text variant="caption" tone="accent" style={styles.nowPlayingLabel}>
                NOW PLAYING
              </Text>
              <Text variant="bodyStrong" numberOfLines={1}>
                {currentTrackData.title}
              </Text>
              <Text variant="caption" tone="secondary" numberOfLines={1}>
                {withFeaturing(currentTrackData.artist, currentTrackData.featuredArtists)}
              </Text>
            </View>
            <Text variant="caption" tone="tertiary">
              {formatSeconds(currentTrackData.durationSeconds)}
            </Text>
          </View>
        </View>
      ) : null}

      {upNextItems.length > 0 ? (
        <View style={styles.sectionHeader}>
          <Text variant="caption" tone="secondary" style={styles.sectionLabel}>
            UP NEXT · {upNextItems.length} {countLabel(upNextItems.length, 'track')}
          </Text>
        </View>
      ) : null}

      <FlatList
        data={upNextItems}
        keyExtractor={(item) => `${item.trackIndex}`}
        renderItem={renderUpNextItem}
        showsVerticalScrollIndicator={false}
        contentContainerStyle={styles.list}
        ListEmptyComponent={
          <View style={styles.empty}>
            <Text variant="label" tone="secondary">
              No upcoming tracks
            </Text>
          </View>
        }
      />

      <ActionSheet
        visible={menuItem != null}
        title={menuItem?.title}
        subtitle={
          menuItem != null ? withFeaturing(menuItem.artist, menuItem.featuredArtists) : undefined
        }
        options={
          menuItem != null
            ? queueMenuOptions(menuItem.queueIndex, {
                currentIndex,
                queueLength: playOrder.length,
                moveQueueItem,
                removeFromQueue,
              })
            : Array.of<ActionSheetOption>()
        }
        onClose={() => setMenuItem(null)}
      />
    </SheetScreen>
  );
}

const styles = StyleSheet.create({
  nowPlaying: {
    marginHorizontal: spacing.lg,
    borderRadius: radius.md,
    paddingVertical: spacing.md,
    paddingHorizontal: spacing.md,
  },
  nowPlayingContent: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
  },
  artworkWrap: { position: 'relative' },
  playBadge: {
    position: 'absolute',
    bottom: -spacing['2xs'],
    right: -spacing['2xs'],
    width: PLAY_BADGE_SIZE,
    height: PLAY_BADGE_SIZE,
    borderRadius: halved(PLAY_BADGE_SIZE),
    alignItems: 'center',
    justifyContent: 'center',
  },
  nowPlayingInfo: { flex: 1, gap: 1 },
  nowPlayingLabel: {
    textTransform: 'uppercase',
    letterSpacing: SECTION_LABEL_LETTER_SPACING,
    fontFamily: fontFamily.bodySemiBold,
  },
  sectionHeader: {
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.lg,
    paddingBottom: spacing.xs,
  },
  sectionLabel: {
    textTransform: 'uppercase',
    letterSpacing: SECTION_LABEL_LETTER_SPACING,
    fontFamily: fontFamily.bodySemiBold,
  },
  list: { paddingBottom: spacing['3xl'] },
  empty: {
    alignItems: 'center',
    paddingTop: spacing['3xl'],
  },
});
