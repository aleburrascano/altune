import { useEffect, type ReactElement } from 'react';
import { StyleSheet, View, ActivityIndicator, type GestureResponderEvent } from 'react-native';
import { Text, spacing, useTheme, Tappable, type TappableProps } from '@shared/ui';
import type { TrackId } from '@shared/catalog';
import type { TrackRowData } from '@features/library/core/library/rows';
import { useLibraryAcquisition } from '@features/library/view/library/Provider';
import { stopRowPress } from '@features/library/view/stopRowPress';

interface LibraryRowFailureProps {
  track: Pick<TrackRowData, 'id' | 'title' | 'failureMessage'>;
  retrying: boolean;
  onRetry: (() => void) | undefined;
}

export function LibraryRowFailure({
  track,
  retrying,
  onRetry,
}: LibraryRowFailureProps): ReactElement {
  const message = track.failureMessage ?? 'Acquisition failed';
  const { recordFailureShownOnce } = useLibraryAcquisition();
  useEffect(() => {
    if (!retrying) recordFailureShownOnce(track.id, message);
  }, [recordFailureShownOnce, track.id, message, retrying]);
  return (
    <View style={styles.failedRow}>
      <Text
        testID={`library-row-failed-${track.id}`}
        variant="caption"
        tone="danger"
        style={styles.failed}
        numberOfLines={1}
      >
        {retrying ? 'Retrying…' : message}
      </Text>
      {onRetry != null ? (
        <LibraryRowRetryAction
          trackId={track.id}
          title={track.title}
          retrying={retrying}
          onRetry={onRetry}
        />
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  failedRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    marginTop: spacing['2xs'],
  },
  failed: { flexShrink: 1 },
});

const RETRY_HIT_SLOP = 8;

interface RetryActionProps {
  trackId: TrackId;
  title: string;
  retrying: boolean;
  onRetry: () => void;
}

type RetryButtonProps = Omit<RetryActionProps, 'retrying'>;

function RetryingIndicator({ trackId }: Pick<RetryActionProps, 'trackId'>): ReactElement {
  const theme = useTheme();
  return (
    <ActivityIndicator
      testID={`library-row-retrying-${trackId}`}
      size="small"
      color={theme.color.accent}
    />
  );
}

function retryPressHandler(onRetry: () => void): (e: GestureResponderEvent) => void {
  return (e) => {
    stopRowPress(e);
    onRetry();
  };
}

type TapProps = Omit<TappableProps, 'action'>;

function retryButtonProps({ trackId, title, onRetry }: RetryButtonProps): TapProps {
  return {
    testID: `library-row-retry-${trackId}`,
    onPress: retryPressHandler(onRetry),
    hitSlop: RETRY_HIT_SLOP,
    accessibilityRole: 'button',
    accessibilityLabel: `Retry acquisition for ${title}`,
  };
}

function RetryButton(props: RetryButtonProps): ReactElement {
  return (
    <Tappable action="library.row.retry" trackId={props.trackId} {...retryButtonProps(props)}>
      <Text variant="caption" tone="accent">
        Retry
      </Text>
    </Tappable>
  );
}

function LibraryRowRetryAction({ retrying, ...rest }: RetryActionProps): ReactElement {
  return retrying ? <RetryingIndicator trackId={rest.trackId} /> : <RetryButton {...rest} />;
}
