import type { ReactElement, ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';
import { Tappable, formatDuration, Row, Text, spacing, useTheme, Artwork } from '@shared/ui';
import type { PinnedStatus } from '@features/library/core/offlineTypes';
import type { MenuAnchor } from '@shared/ui';
import {
  LibraryRowMoreButton,
  LibraryRowPinnedIcon,
} from '@features/library/view/library/row/Accessories';
import { rowSurfaceStyle } from '@features/library/view/library/row/style';
import type { TrackRowData } from '@features/library/core/library/rows';
import { isReady } from '@shared/catalog';

interface LibraryRowPlaybackProps {
  track: TrackRowData;
  a11yLabel: string;
  pinned: PinnedStatus | undefined;
  onPlay: (() => void) | undefined;
  onPress: () => void;
  onMore: (anchor: MenuAnchor) => void;
  onLongPress: (() => void) | undefined;
  children: ReactNode;
}

export function LibraryRowPlayback({
  track,
  a11yLabel,
  pinned,
  onPlay,
  onPress,
  onMore,
  onLongPress,
  children,
}: LibraryRowPlaybackProps): ReactElement {
  const theme = useTheme();
  const duration =
    track.durationSeconds != null && track.durationSeconds > 0
      ? formatDuration(track.durationSeconds)
      : null;

  function playOrOpenTrack(): void {
    if (isReady(track.status) && onPlay) {
      onPlay();
      return;
    }
    onPress();
  }

  return (
    <Tappable
      action="library.row.open"
      trackId={track.id}
      testID={`library-row-${track.id}`}
      onPress={playOrOpenTrack}
      {...(onLongPress != null ? { onLongPress } : undefined)}
      accessibilityRole="button"
      accessibilityLabel={a11yLabel}
      style={rowSurfaceStyle(theme, null)}
    >
      <Row
        leading={
          <Artwork uri={track.artworkUrl} size={48} radius={6} accessibilityLabel="Album art" />
        }
        trailing={
          <View style={styles.trailing}>
            <LibraryRowPinnedIcon trackId={track.id} status={pinned} />
            {duration != null ? (
              <Text variant="caption" tone="tertiary">
                {duration}
              </Text>
            ) : null}
            <LibraryRowMoreButton trackId={track.id} title={track.title} onMore={onMore} />
          </View>
        }
      >
        {children}
      </Row>
    </Tappable>
  );
}

const styles = StyleSheet.create({
  trailing: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
});
