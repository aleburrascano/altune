import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Tappable, Text, spacing, formatDuration } from '@shared/ui';
import type { TrackRowModel } from '@features/search/core/detailRows';
import { sharedStyles } from '@features/search/view/detailStyles';
import { TrackSaveControl } from '@features/search/view/SaveControls';

interface AlbumTrackRowProps {
  row: TrackRowModel;
}

interface RowPlace {
  position: number;
  duration: string | null;
}

function rowPositionAndDuration(row: TrackRowModel): RowPlace {
  const position = row.trackPosition ?? row.index + 1;
  const duration = row.durationSeconds != null ? formatDuration(row.durationSeconds) : null;
  return { position, duration };
}

function rowLabel(position: number, title: string, duration: string | null): string {
  return `Track ${position}: ${title}${duration !== null && duration !== '' ? `, ${duration}` : ''}`;
}

interface RowSubtitleProps {
  subtitle: string;
}

function RowSubtitle({ subtitle }: RowSubtitleProps): ReactElement | null {
  return subtitle.length > 0 ? (
    <Text variant="label" tone="secondary" numberOfLines={1}>
      {subtitle}
    </Text>
  ) : null;
}

interface RowDurationProps {
  duration: string | null;
}

function RowDuration({ duration }: RowDurationProps): ReactElement | null {
  return duration !== null && duration !== '' ? (
    <Text variant="label" tone="tertiary" style={styles.duration}>
      {duration}
    </Text>
  ) : null;
}

export function AlbumTrackRow({ row }: AlbumTrackRowProps): ReactElement {
  const { position, duration } = rowPositionAndDuration(row);

  return (
    <Tappable
      action="search.detail.album.track"
      testID={`detail-track-${row.index}`}
      onPress={row.onPress}
      accessibilityRole="button"
      accessibilityLabel={rowLabel(position, row.title, duration)}
      style={({ pressed }) => [sharedStyles.trackRow, pressed ? sharedStyles.pressed : null]}
    >
      <Text variant="label" tone="tertiary" style={styles.position}>
        {position}
      </Text>
      <View style={sharedStyles.trackInfo}>
        <Text variant="body" numberOfLines={1}>
          {row.title}
        </Text>
        <RowSubtitle subtitle={row.subtitle} />
      </View>
      <RowDuration duration={duration} />
      <TrackSaveControl
        testID={`detail-track-save-${row.index}`}
        owned={row.owned}
        title={row.title}
        identityKey={row.identityKey}
        savingInBatch={row.savingInBatch}
        onPress={row.onQuickSave}
      />
    </Tappable>
  );
}

const POSITION_COLUMN_WIDTH = 24;

const styles = StyleSheet.create({
  position: { width: POSITION_COLUMN_WIDTH, textAlign: 'center' },
  duration: { marginRight: spacing.xs, fontVariant: ['tabular-nums'] },
});
