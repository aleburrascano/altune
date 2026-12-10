import { useSyncExternalStore, type ReactElement } from 'react';
import { StyleSheet } from 'react-native';
import { isFailed } from '@shared/catalog';
import { Text, spacing } from '@shared/ui';
import { LibraryRowFailure } from '@features/library/view/library/row/Failure';
import { acquisitionProgressLabel, albumSuffix } from '@features/library/core/library/rowLabels';
import type { TrackRowData } from '@features/library/core/library/rows';
import { useLibraryAcquisition } from '@features/library/view/library/Provider';

interface LibraryRowDetailsProps {
  track: TrackRowData;
  isPlaying: boolean;
  retrying: boolean;
  onRetry: (() => void) | undefined;
}

export function LibraryRowDetails({
  track,
  isPlaying,
  retrying,
  onRetry,
}: LibraryRowDetailsProps): ReactElement {
  const { subscribeDownloads, downloadLabelOf } = useLibraryAcquisition();
  const phaseLabel = useSyncExternalStore(subscribeDownloads, () => downloadLabelOf(track.id));
  const progress = acquisitionProgressLabel(phaseLabel, track.status);
  return (
    <>
      <Text
        variant="bodyStrong"
        numberOfLines={1}
        {...(isPlaying ? { tone: 'accent' as const } : undefined)}
      >
        {track.title}
      </Text>
      <Text variant="label" tone="secondary" numberOfLines={1} style={styles.subtitle}>
        {track.artistLine}
        {albumSuffix(track.album)}
      </Text>
      {progress != null ? (
        <Text
          testID={`library-row-pending-${track.id}`}
          variant="caption"
          tone="tertiary"
          style={styles.pending}
        >
          {progress}
        </Text>
      ) : null}
      {isFailed(track.status) ? (
        <LibraryRowFailure track={track} retrying={retrying} onRetry={onRetry} />
      ) : null}
    </>
  );
}

const styles = StyleSheet.create({
  subtitle: { marginTop: spacing['2xs'] },
  pending: { marginTop: spacing['2xs'] },
});
