import { useQueuePlayback, useQueueStore } from '@features/playback/view/queue/usePlayerQueue';
import { useEffect, useState } from 'react';
import { Animated, StyleSheet, View } from 'react-native';
import { Pause, Play, RotateCcw, SkipForward } from 'lucide-react-native';
import { withFeaturing, type PlaybackTrack } from '@shared/catalog';
import { usePlayback } from '@features/playback/view/usePlayback';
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
  endedLabel,
  isPreviewTrack,
  libraryTrackId,
  statusFlagsOf,
} from '@features/playback/core/playerStatus';
import { usePlayerNavigation } from '@features/playback/view/PlayerProvider';

interface MiniControl {
  action: string;
  icon: typeof Play;
  label: string;
  onPress: () => void;
}

interface MiniControlInputs {
  mustSkipToRecover: boolean;
  isError: boolean;
  isPlaying: boolean;
  skipToNext: () => void;
  retry: () => void;
  pause: () => void;
  resume: () => void;
}

function miniControlFor(inputs: MiniControlInputs): MiniControl {
  if (inputs.mustSkipToRecover) {
    return {
      action: 'playback.mini.skip',
      icon: SkipForward,
      label: 'Skip track',
      onPress: inputs.skipToNext,
    };
  }
  if (inputs.isError) {
    return {
      action: 'playback.mini.retry',
      icon: RotateCcw,
      label: 'Retry',
      onPress: inputs.retry,
    };
  }
  if (inputs.isPlaying) {
    return {
      action: 'playback.mini.play_pause',
      icon: Pause,
      label: 'Pause',
      onPress: inputs.pause,
    };
  }
  return { action: 'playback.mini.play_pause', icon: Play, label: 'Play', onPress: inputs.resume };
}

interface MiniSubtitleInputs {
  track: PlaybackTrack;
  isError: boolean;
  isEnded: boolean;
  isPreview: boolean;
  errorMessage: string | null;
  artistText: string;
}

function miniSubtitleFor(inputs: MiniSubtitleInputs): string {
  if (inputs.isError) return inputs.errorMessage ?? 'Playback error';
  if (inputs.isEnded) return endedLabel(inputs.track);
  return inputs.isPreview ? `${inputs.artistText} · Preview` : inputs.artistText;
}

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

  const control = miniControlFor({
    mustSkipToRecover,
    isError,
    isPlaying,
    skipToNext,
    retry,
    pause,
    resume,
  });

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
            {miniSubtitleFor({ track, isError, isEnded, isPreview, errorMessage, artistText })}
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
