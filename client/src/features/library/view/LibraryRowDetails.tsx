import { useSyncExternalStore, type ReactElement } from 'react';
import { StyleSheet } from 'react-native';
import { isFailedTrack, withFeaturing } from '@shared/catalog';
import { Text, spacing } from '@shared/ui';
import { LibraryRowFailure } from '@features/library/view/LibraryRowFailure';
import { acquisitionProgressLabel, albumSuffix } from '@features/library/core/libraryRowLabels';
import type { TrackResponse } from '@shared/catalog';
import { useLibraryAcquisition } from '@features/library/view/LibraryProvider';

interface LibraryRowDetailsProps {
  track: TrackResponse;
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
  const progress = acquisitionProgressLabel(phaseLabel, track.acquisition_status);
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
        {withFeaturing(track.artist, track.featured_artists)}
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
      {isFailedTrack(track) ? (
        <LibraryRowFailure track={track} retrying={retrying} onRetry={onRetry} />
      ) : null}
    </>
  );
}

const styles = StyleSheet.create({
  subtitle: { marginTop: spacing['2xs'] },
  pending: { marginTop: spacing['2xs'] },
});
