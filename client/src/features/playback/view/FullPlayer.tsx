import { useQueueStore } from '@features/playback/view/usePlayerQueue';
import { useState } from 'react';
import { StyleSheet, useWindowDimensions, View } from 'react-native';
import { ListMusic, Mic2, MoreHorizontal, Pause, Play, RotateCcw } from 'lucide-react-native';
import {
  withFeaturing,
  type PlaybackErrorKind,
  type PlaybackStatus,
  type PlaybackTrack,
  type TrackId,
} from '@shared/catalog';
import { usePlayerNavigation } from '@features/playback/view/PlayerProvider';
import { shouldRestartOnPrevious } from '@features/playback/core/restartOnPrevious';
import {
  canRetryPlaybackError,
  endedLabel,
  isPreviewTrack,
  libraryTrackId,
} from '@features/playback/core/playerStatus';
import { PlayerOptionsSheets } from '@features/playback/view/PlayerOptionsSheets';
import { Scrubber } from '@features/playback/view/Scrubber';
import { VolumeSlider } from '@features/playback/view/VolumeSlider';
import {
  SheetHeader,
  SheetHeaderCenter,
  SheetHeaderTrailing,
  SheetScreen,
} from '@features/playback/view/SheetHeader';
import { TransportControls } from '@features/playback/view/TransportControls';
import { usePlaybackTransport } from '@features/playback/view/usePlaybackTransport';
import {
  Artwork,
  Text,
  Button,
  IconButton,
  useTheme,
  halved,
  touchTarget,
  radius,
  spacing,
} from '@shared/ui';

interface StatusDisplay {
  label: string;
  tone: 'danger' | 'warning' | 'secondary';
}

const ARTWORK_SIDE_MARGINS = 2;

function getStatusDisplay(status: PlaybackStatus, track: PlaybackTrack): StatusDisplay {
  const isPreview = isPreviewTrack(track);
  if (status === 'error') return { label: 'Error', tone: 'danger' };
  if (status === 'ended') {
    return { label: endedLabel(track), tone: 'warning' };
  }
  return {
    label: isPreview ? 'Preview' : 'Now Playing',
    tone: isPreview ? 'warning' : 'secondary',
  };
}

interface PlayButtonProps {
  isPlaying: boolean;
  isEnded: boolean;
  onPress: () => void;
  trackId?: TrackId | undefined;
}

const PLAY_BUTTON_FACES = {
  pause: { icon: Pause, label: 'Pause' },
  replay: { icon: RotateCcw, label: 'Play again' },
  play: { icon: Play, label: 'Play' },
};

function playButtonFace({ isPlaying, isEnded }: Pick<PlayButtonProps, 'isPlaying' | 'isEnded'>) {
  if (isPlaying) return PLAY_BUTTON_FACES.pause;
  return isEnded ? PLAY_BUTTON_FACES.replay : PLAY_BUTTON_FACES.play;
}

function PlayButton({ isPlaying, isEnded, onPress, trackId }: PlayButtonProps) {
  const theme = useTheme();
  const face = playButtonFace({ isPlaying, isEnded });
  return (
    <View style={[styles.playButton, { backgroundColor: theme.color.accent }]}>
      <IconButton
        action="playback.full.play_pause"
        trackId={trackId}
        icon={face.icon}
        size={32}
        color={theme.color.onAccent}
        onPress={onPress}
        accessibilityLabel={face.label}
      />
    </View>
  );
}

interface ErrorActionProps {
  errorKind: PlaybackErrorKind | null;
  hasNext: boolean;
  onRetry: () => void;
  onSkip: () => void;
}

function ErrorAction({ errorKind, hasNext, onRetry, onSkip }: ErrorActionProps) {
  if (canRetryPlaybackError(errorKind))
    return <Button action="playback.full.retry" label="Retry" onPress={onRetry} haptic />;
  if (!hasNext) return null;
  return <Button action="playback.full.skip" label="Skip track" onPress={onSkip} haptic />;
}

export function FullPlayer() {
  const {
    status,
    track,
    positionMs,
    durationMs,
    seekTo,
    retry,
    errorKind,
    skipToNext,
    toggleShuffle,
    cycleRepeatMode,
    shuffled,
    repeatMode,
    hasNext,
    hasPrevious,
    isPlaying,
    isEnded,
    isError,
    onPrevious,
    onPlayPause,
  } = usePlaybackTransport();
  const [optionsOpen, setOptionsOpen] = useState(false);
  const queueLength = useQueueStore((s) => s.playOrder.length);
  const theme = useTheme();
  const navigation = usePlayerNavigation();
  const { width: screenWidth } = useWindowDimensions();
  const artworkSize = screenWidth - spacing['3xl'] * ARTWORK_SIDE_MARGINS;
  const shadowStyle = { boxShadow: `0 8px 24px ${theme.color.accent}59` };

  if (!track) {
    return null;
  }

  const isPreview = isPreviewTrack(track);

  const { label: statusLabel, tone: statusTone } = getStatusDisplay(status, track);

  const dimColor = theme.color.textTertiary;
  const activeColor = theme.color.accent;

  const playButton = (
    <PlayButton
      isPlaying={isPlaying}
      isEnded={isEnded}
      onPress={onPlayPause}
      trackId={libraryTrackId(track)}
    />
  );

  const errorControls = (
    <View style={styles.errorControls}>
      <ErrorAction errorKind={errorKind} hasNext={hasNext} onRetry={retry} onSkip={skipToNext} />
    </View>
  );

  const previewControls = (
    <View style={styles.controls}>
      <View style={styles.controlSpacer} />
      {playButton}
      <View style={styles.controlSpacer} />
    </View>
  );

  const transportControls = (
    <View style={styles.controls}>
      <TransportControls
        shuffled={shuffled}
        repeatMode={repeatMode}
        hasNext={hasNext}
        hasPrevious={hasPrevious}
        canRestart={shouldRestartOnPrevious(positionMs)}
        smallIconSize={20}
        largeIconSize={24}
        dimColor={dimColor}
        activeColor={activeColor}
        primaryColor={theme.color.textPrimary}
        onToggleShuffle={toggleShuffle}
        onPrevious={onPrevious}
        onNext={skipToNext}
        onCycleRepeat={cycleRepeatMode}
        center={playButton}
      />
    </View>
  );

  const playbackControls = isPreview ? previewControls : transportControls;

  return (
    <SheetScreen>
      <SheetHeader onClose={() => navigation.close()} closeLabel="Close player">
        <SheetHeaderCenter>
          <Text variant="caption" tone={statusTone}>
            {statusLabel}
          </Text>
        </SheetHeaderCenter>
        <SheetHeaderTrailing>
          <IconButton
            action="playback.full.lyrics"
            icon={Mic2}
            size={20}
            onPress={() => navigation.openLyrics()}
            accessibilityLabel="View lyrics"
          />
          {queueLength > 1 ? (
            <IconButton
              action="playback.full.queue"
              icon={ListMusic}
              size={22}
              onPress={() => navigation.openQueue()}
              accessibilityLabel="View queue"
            />
          ) : null}
          <IconButton
            action="playback.full.options"
            icon={MoreHorizontal}
            size={22}
            onPress={() => setOptionsOpen(true)}
            accessibilityLabel="Player options"
          />
        </SheetHeaderTrailing>
      </SheetHeader>

      <View style={styles.artworkContainer}>
        <View style={shadowStyle}>
          <Artwork uri={track.artworkUrl} size={artworkSize} radius={radius.lg} />
        </View>
      </View>

      <View style={styles.info}>
        <Text variant="displayL" numberOfLines={2}>
          {track.title}
        </Text>
        <Text variant="body" tone="secondary" numberOfLines={1}>
          {withFeaturing(track.artist, track.featuredArtists)}
        </Text>
      </View>

      <Scrubber positionMs={positionMs} durationMs={durationMs} onSeek={seekTo} />

      <VolumeSlider />

      {isError ? errorControls : playbackControls}

      <PlayerOptionsSheets open={optionsOpen} onClose={() => setOptionsOpen(false)} />
    </SheetScreen>
  );
}

const PLAY_BUTTON_SIZE = 64;

const styles = StyleSheet.create({
  artworkContainer: {
    alignItems: 'center',
    paddingHorizontal: spacing['3xl'],
    paddingBottom: spacing['3xl'],
  },
  info: {
    paddingHorizontal: spacing['2xl'],
    paddingBottom: spacing.xl,
    gap: spacing.xs,
  },
  controls: {
    flexDirection: 'row',
    justifyContent: 'center',
    alignItems: 'center',
    paddingTop: spacing['2xl'],
    gap: spacing.xl,
  },
  controlSpacer: {
    width: touchTarget,
  },
  errorControls: {
    alignItems: 'center',
    paddingTop: spacing['2xl'],
  },
  playButton: {
    width: PLAY_BUTTON_SIZE,
    height: PLAY_BUTTON_SIZE,
    borderRadius: halved(PLAY_BUTTON_SIZE),
    alignItems: 'center',
    justifyContent: 'center',
  },
});
