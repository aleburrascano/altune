import { type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Skeleton, radius, spacing } from '@shared/ui';
import { DISCOGRAPHY_SKELETON_CARD_SIZE } from '@features/search/view/detailStyles';

const DEFAULT_TRACK_ROWS = 6;
const CAPTION_WIDTH_RATIO = 0.6;
const ALBUM_SKELETON_COUNT = 3;

interface TrackRowsSkeletonProps {
  count?: number;
  testID?: string;
}

export function TrackRowsSkeleton({
  count = DEFAULT_TRACK_ROWS,
  testID,
}: TrackRowsSkeletonProps): ReactElement {
  return (
    <View
      testID={testID}
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
    >
      {Array.from({ length: count }, (_, i) => (
        <View key={i} style={styles.row}>
          <Skeleton width={40} height={40} radius={radius.sm} />
          <View style={styles.rowText}>
            <Skeleton width="65%" height={13} />
            <Skeleton width="40%" height={11} style={styles.rowSub} />
          </View>
          <Skeleton width={24} height={24} radius={12} />
        </View>
      ))}
    </View>
  );
}

function AlbumCardSkeleton(): ReactElement {
  return (
    <View>
      <Skeleton
        width={DISCOGRAPHY_SKELETON_CARD_SIZE}
        height={DISCOGRAPHY_SKELETON_CARD_SIZE}
        radius={radius.md}
      />
      <Skeleton width={DISCOGRAPHY_SKELETON_CARD_SIZE} height={12} style={styles.cardTitle} />
      <Skeleton
        width={DISCOGRAPHY_SKELETON_CARD_SIZE * CAPTION_WIDTH_RATIO}
        height={10}
        style={styles.cardSub}
      />
    </View>
  );
}

const HIDDEN = {
  accessibilityElementsHidden: true,
  importantForAccessibility: 'no-hide-descendants',
} as const;

export function AlbumCardsSkeleton(): ReactElement {
  return (
    <View testID="detail-discography-skeleton" style={styles.cardRow} {...HIDDEN}>
      {Array.from({ length: ALBUM_SKELETON_COUNT }, (_, i) => (
        <AlbumCardSkeleton key={i} />
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    paddingVertical: spacing.sm,
  },
  rowText: { flex: 1 },
  rowSub: { marginTop: spacing.xs },
  cardRow: { flexDirection: 'row', gap: spacing.md },
  cardTitle: { marginTop: spacing.sm },
  cardSub: { marginTop: spacing.xs },
});
