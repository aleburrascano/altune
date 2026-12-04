import { type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { EllipsisVertical } from 'lucide-react-native';
import ReanimatedSwipeable from 'react-native-gesture-handler/ReanimatedSwipeable';
import Reanimated, { type SharedValue, useAnimatedStyle } from 'react-native-reanimated';

import { Artwork, IconButton, Tappable, Text, useTheme, radius, spacing } from '@shared/ui';
import { withFeaturing } from '@shared/catalog';
import type { Theme } from '@shared/ui';
import { formatSeconds, type QueueItem } from '@features/playback/core/upNextQueue';

const REMOVE_ACTION_WIDTH = 80;

interface RemoveActionProps {
  drag: SharedValue<number>;
  theme: Theme;
}

function useRemoveActionStyle(drag: SharedValue<number>) {
  return useAnimatedStyle(() => ({
    transform: [{ translateX: drag.value + REMOVE_ACTION_WIDTH }],
  }));
}

interface RemoveLabelProps {
  color: string;
}

function RemoveLabel({ color }: RemoveLabelProps): ReactElement {
  return (
    <Text variant="label" style={{ color }}>
      Remove
    </Text>
  );
}

function RemoveAction({ drag, theme }: RemoveActionProps): ReactElement {
  const style = useRemoveActionStyle(drag);
  const background = { backgroundColor: theme.color.danger };
  return (
    <Reanimated.View style={[rowStyles.removeAction, background, style]}>
      <RemoveLabel color={theme.color.onAccent} />
    </Reanimated.View>
  );
}

interface QueueRowProps {
  item: QueueItem;
  onSkip: (queueIndex: number) => void;
  onRemove: (queueIndex: number) => void;
  onOpenMenu: (item: QueueItem) => void;
}

export function QueueRow({ item, onSkip, onRemove, onOpenMenu }: QueueRowProps): ReactElement {
  const theme = useTheme();
  return (
    <ReanimatedSwipeable
      friction={2}
      rightThreshold={40}
      renderRightActions={(_prog, drag) => <RemoveAction drag={drag} theme={theme} />}
      onSwipeableOpen={() => onRemove(item.queueIndex)}
    >
      <Tappable
        action="playback.queue.skip_to"
        onPress={() => onSkip(item.queueIndex)}
        style={[rowStyles.row, { backgroundColor: theme.color.canvas }]}
        accessibilityRole="button"
        accessibilityLabel={`${item.title} by ${item.artist}`}
      >
        <Artwork uri={item.artworkUrl} size={40} radius={radius.sm} />
        <View style={rowStyles.rowInfo}>
          <Text variant="label" numberOfLines={1}>
            {item.title}
          </Text>
          <Text variant="caption" tone="secondary" numberOfLines={1}>
            {withFeaturing(item.artist, item.featuredArtists)}
          </Text>
        </View>
        <Text variant="caption" tone="tertiary">
          {formatSeconds(item.durationSeconds)}
        </Text>
        <IconButton
          action="playback.queue.row_menu"
          icon={EllipsisVertical}
          size={18}
          onPress={() => onOpenMenu(item)}
          accessibilityLabel={`Options for ${item.title}`}
        />
      </Tappable>
    </ReanimatedSwipeable>
  );
}

const rowStyles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    gap: spacing.sm,
  },
  rowInfo: { flex: 1, gap: spacing['2xs'] },
  removeAction: {
    justifyContent: 'center',
    alignItems: 'center',
    width: REMOVE_ACTION_WIDTH,
  },
});
