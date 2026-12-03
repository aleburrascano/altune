import { useQueuePlayback, useQueueStore } from '@features/player/view/usePlayerQueue';
import { useEffect, useState } from 'react';
import { Animated, StyleSheet, View } from 'react-native';
import { Pause, Play, RotateCcw, SkipForward } from 'lucide-react-native';
import { withFeaturing } from '@shared/catalog';
import { usePlayback } from '@features/player/view/usePlayback';
import {
  useWideWebLayout,
  Artwork,
  Text,
  IconButton,
  Tappable,
  useTheme,
  radius,
  spacing,
} from '@shared/ui';
import {
  canRetryPlaybackError,
  FINISHED_LABEL,
  PREVIEW_ENDED_LABEL,
  isPreviewTrack,
  libraryTrackId,
  statusFlagsOf,
} from '@features/player/core/playerStatus';
import { usePlayerNavigation } from '@features/player/view/PlayerProvider';

export function MiniPlayer() {
  const { status, track, positionMs, durationMs, pause, resume, retry, errorMessage, errorKind } =
    usePlayback();
  const { skipToNext } = useQueuePlayback(usePlayback());
  const showSkipNext = useQueueStore((s) => s.hasNext());
  const theme = useTheme();
  const navigation = usePlayerNavigation();
  const isWideWeb = useWideWebLayout();

  const [progressAnim] = useState(() => new Animated.Value(0));

  useEffect(() => {
    const target = durationMs > 0 ? positionMs / durationMs : 0;
    Animated.timing(progressAnim, {
      toValue: target,
      duration: 200,
      useNativeDriver: false,
    }).start();
  }, [positionMs, durationMs, progressAnim]);

  if (!track || status === 'idle' || isWideWeb) {
    return null;
  }

  const { isPlaying, isError, isEnded } = statusFlagsOf(status);
  const isPreview = isPreviewTrack(track);

  const artistText = withFeaturing(track.artist, track.featuredArtists);

  const progressWidth = progressAnim.interpolate({
    inputRange: [0, 1],
    outputRange: ['0%', '100%'],
  });

  const mustSkipToRecover = isError && !canRetryPlaybackError(errorKind);

  const control = mustSkipToRecover
    ? { action: 'playback.mini.skip', icon: SkipForward, label: 'Skip track', onPress: skipToNext }
    : isError
      ? { action: 'playback.mini.retry', icon: RotateCcw, label: 'Retry', onPress: retry }
      : isPlaying
        ? { action: 'playback.mini.play_pause', icon: Pause, label: 'Pause', onPress: pause }
        : { action: 'playback.mini.play_pause', icon: Play, label: 'Play', onPress: resume };

  return (
    <Tappable
      action="playback.mini.open_player"
      testID="mini-player"
      onPress={() => navigation.openPlayer()}
      style={[
        styles.container,
        { backgroundColor: theme.color.surface1, borderTopColor: theme.color.border },
      ]}
      accessibilityRole="button"
      accessibilityLabel={
        isPreview
          ? `Preview: ${track.title} by ${track.artist}`
          : `Now playing: ${track.title} by ${track.artist}`
      }
    >
      <View style={[styles.progressTrack, { backgroundColor: theme.color.border }]}>
        <Animated.View
          style={[
            styles.progressFill,
            { width: progressWidth, backgroundColor: theme.color.accent },
          ]}
        />
      </View>
      <View style={styles.content}>
        <Artwork uri={track.artworkUrl} size={44} radius={radius.sm} />
        <View style={styles.info}>
          <Text variant="label" numberOfLines={1}>
            {track.title}
          </Text>
          <Text variant="caption" tone="secondary" numberOfLines={1}>
            {isError
              ? (errorMessage ?? 'Playback error')
              : isEnded
                ? isPreview
                  ? PREVIEW_ENDED_LABEL
                  : FINISHED_LABEL
                : isPreview
                  ? `${artistText} · Preview`
                  : artistText}
          </Text>
        </View>
        <IconButton
          action={control.action}
          trackId={libraryTrackId(track)}
          icon={control.icon}
          size={22}
          onPress={control.onPress}
          accessibilityLabel={control.label}
        />
        {showSkipNext && !isPreview && !mustSkipToRecover ? (
          <IconButton
            action="playback.mini.next"
            icon={SkipForward}
            size={18}
            onPress={skipToNext}
            accessibilityLabel="Next track"
          />
        ) : null}
      </View>
    </Tappable>
  );
}

const PROGRESS_HEIGHT = 2;

const styles = StyleSheet.create({
  container: {
    borderTopWidth: StyleSheet.hairlineWidth,
  },
  progressTrack: {
    height: PROGRESS_HEIGHT,
  },
  progressFill: {
    height: PROGRESS_HEIGHT,
  },
  content: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    gap: spacing.md,
  },
  info: {
    flex: 1,
    gap: spacing['2xs'],
  },
});
