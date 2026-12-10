import { useState } from 'react';
import { StyleSheet, View, type StyleProp, type ViewStyle } from 'react-native';
import {
  ListMusic,
  Mic2,
  MoreHorizontal,
  Pause,
  Play,
  RotateCcw,
  SkipForward,
} from 'lucide-react-native';
import { withFeaturing, type PlaybackTrack, type TrackId } from '@shared/catalog';
import { shouldRestartOnPrevious } from '@features/playback/core/restartOnPrevious';
import { Artwork, Text, IconButton, Tappable, useTheme, radius, spacing } from '@shared/ui';
import {
  canRetryPlaybackError,
  endedLabel,
  isPreviewTrack,
  libraryTrackId,
} from '@features/playback/core/playerStatus';
import { PlayerOptionsSheets } from '@features/playback/view/PlayerOptionsSheets';
import { Scrubber } from '@features/playback/view/Scrubber';
import { VolumeSlider } from '@features/playback/view/VolumeSlider';
import { TransportControls } from '@features/playback/view/TransportControls';
import { usePlaybackTransport } from '@features/playback/view/usePlaybackTransport';
import { usePlayerNavigation } from '@features/playback/view/PlayerProvider';
import type { PlayerNavigation } from '@features/playback/ports/ports';

type Transport = ReturnType<typeof usePlaybackTransport>;
type Theme = ReturnType<typeof useTheme>;

interface Flags {
  isError: boolean;
  isEnded: boolean;
  isPreview: boolean;
}

function statusLine(
  { isError, isEnded, isPreview }: Flags,
  errorMessage: string | null,
  artistText: string,
  endedText: string,
) {
  if (isError) return errorMessage ?? 'Playback error';
  if (isEnded) return endedText;
  return isPreview ? `${artistText} · Preview` : artistText;
}

function barStatus(transport: Transport, track: PlaybackTrack) {
  const isPreview = isPreviewTrack(track);
  const artistText = withFeaturing(track.artist, track.featuredArtists);
  return statusLine(
    { isError: transport.isError, isEnded: transport.isEnded, isPreview },
    transport.errorMessage,
    artistText,
    endedLabel(track),
  );
}

interface RetryOrSkipProps {
  hasNext: boolean;
  onSkip: () => void;
}

function RetryOrSkip({ hasNext, onSkip }: RetryOrSkipProps) {
  if (!hasNext) return null;
  return (
    <IconButton
      action="playback.bar.skip"
      icon={SkipForward}
      onPress={onSkip}
      accessibilityLabel="Skip track"
    />
  );
}

interface ErrorControlProps {
  errorKind: Transport['errorKind'];
  hasNext: boolean;
  onRetry: () => void;
  onSkip: () => void;
}

function ErrorControl({ errorKind, hasNext, onRetry, onSkip }: ErrorControlProps) {
  if (canRetryPlaybackError(errorKind))
    return (
      <IconButton
        action="playback.bar.retry"
        icon={RotateCcw}
        onPress={onRetry}
        accessibilityLabel="Retry"
      />
    );
  return <RetryOrSkip hasNext={hasNext} onSkip={onSkip} />;
}

interface EmptyBarProps {
  barStyle: StyleProp<ViewStyle>;
}

function EmptyBar({ barStyle }: EmptyBarProps) {
  return (
    <View testID="player-bar" style={barStyle}>
      <Text variant="label" tone="secondary">
        Pick something to play
      </Text>
    </View>
  );
}

interface BarLineProps {
  line: string;
}

function BarLine({ line }: BarLineProps) {
  return (
    <Text variant="caption" tone="secondary" numberOfLines={1}>
      {line}
    </Text>
  );
}

interface BarInfoProps {
  title: string;
  line: string;
}

function BarInfo({ title, line }: BarInfoProps) {
  return (
    <View style={styles.info}>
      <Text variant="label" numberOfLines={1}>
        {title}
      </Text>
      <BarLine line={line} />
    </View>
  );
}

interface BarHeaderProps {
  track: PlaybackTrack;
  line: string;
  onOpenPlayer: () => void;
}

function openPlayerLabel(track: PlaybackTrack) {
  return `Open player: ${track.title} by ${track.artist}`;
}

interface BarHeaderArtProps {
  track: PlaybackTrack;
  line: string;
}

function BarHeaderArt({ track, line }: BarHeaderArtProps) {
  return (
    <>
      <Artwork uri={track.artworkUrl} size={44} radius={radius.sm} />
      <BarInfo title={track.title} line={line} />
    </>
  );
}

function headerPressable(track: PlaybackTrack, onOpenPlayer: () => void) {
  return {
    action: 'playback.bar.open_player',
    onPress: onOpenPlayer,
    style: styles.header,
    accessibilityRole: 'button' as const,
    accessibilityLabel: openPlayerLabel(track),
  };
}

function BarHeader({ track, line, onOpenPlayer }: BarHeaderProps) {
  return (
    <Tappable {...headerPressable(track, onOpenPlayer)}>
      <BarHeaderArt track={track} line={line} />
    </Tappable>
  );
}

interface PlayPauseProps {
  isPlaying: boolean;
  isEnded: boolean;
  onPlayPause: () => void;
  trackId?: TrackId | undefined;
}

const PLAY_PAUSE_FACES = {
  pause: { icon: Pause, label: 'Pause' },
  replay: { icon: RotateCcw, label: 'Play again' },
  play: { icon: Play, label: 'Play' },
};

function playPauseFace(p: PlayPauseProps) {
  if (p.isPlaying) return PLAY_PAUSE_FACES.pause;
  return p.isEnded ? PLAY_PAUSE_FACES.replay : PLAY_PAUSE_FACES.play;
}

function playPausePress(p: PlayPauseProps) {
  const face = playPauseFace(p);
  return {
    icon: face.icon,
    trackId: p.trackId,
    onPress: p.onPlayPause,
    accessibilityLabel: face.label,
  };
}

function PlayPauseControl(props: PlayPauseProps) {
  const press = playPausePress(props);
  return <IconButton action="playback.bar.play_pause" size={22} {...press} />;
}

function transportFlags(transport: Transport) {
  return {
    shuffled: transport.shuffled,
    repeatMode: transport.repeatMode,
    hasNext: transport.hasNext,
    hasPrevious: transport.hasPrevious,
    canRestart: shouldRestartOnPrevious(transport.positionMs),
  };
}

function transportHandlers(transport: Transport) {
  return {
    onToggleShuffle: transport.toggleShuffle,
    onPrevious: transport.onPrevious,
    onNext: transport.skipToNext,
    onCycleRepeat: transport.cycleRepeatMode,
  };
}

function transportColors(theme: Theme) {
  return {
    dimColor: theme.color.textTertiary,
    activeColor: theme.color.accent,
    primaryColor: theme.color.textPrimary,
  };
}

interface BarTransportProps {
  transport: Transport;
  theme: Theme;
  track: PlaybackTrack;
}

function BarTransport({ transport, theme, track }: BarTransportProps) {
  const center = (
    <PlayPauseControl
      isPlaying={transport.isPlaying}
      isEnded={transport.isEnded}
      onPlayPause={transport.onPlayPause}
      trackId={libraryTrackId(track)}
    />
  );
  return (
    <TransportControls
      {...transportFlags(transport)}
      {...transportHandlers(transport)}
      {...transportColors(theme)}
      smallIconSize={18}
      largeIconSize={20}
      center={center}
    />
  );
}

function BarMiddle({ transport, theme, track }: BarTransportProps) {
  if (transport.isError) {
    return (
      <ErrorControl
        errorKind={transport.errorKind}
        hasNext={transport.hasNext}
        onRetry={transport.retry}
        onSkip={transport.skipToNext}
      />
    );
  }
  return (
    <View style={styles.transport}>
      <BarTransport transport={transport} theme={theme} track={track} />
    </View>
  );
}

interface ActionsProps {
  onLyrics: () => void;
  onQueue: () => void;
  onOptions: () => void;
}

function BarActions({ onLyrics, onQueue, onOptions }: ActionsProps) {
  return (
    <>
      <IconButton
        action="playback.bar.lyrics"
        icon={Mic2}
        size={20}
        onPress={onLyrics}
        accessibilityLabel="View lyrics"
      />
      <IconButton
        action="playback.bar.queue"
        icon={ListMusic}
        size={20}
        onPress={onQueue}
        accessibilityLabel="View queue"
      />
      <IconButton
        action="playback.bar.options"
        icon={MoreHorizontal}
        size={20}
        onPress={onOptions}
        accessibilityLabel="Player options"
      />
    </>
  );
}

interface FooterProps {
  transport: Transport;
  navigation: PlayerNavigation;
  optionsOpen: boolean;
  setOptionsOpen: (open: boolean) => void;
}

function BarFooter({ transport, navigation, optionsOpen, setOptionsOpen }: FooterProps) {
  return (
    <>
      <View style={styles.scrubber}>
        <Scrubber
          positionMs={transport.positionMs}
          durationMs={transport.durationMs}
          onSeek={transport.seekTo}
        />
      </View>
      <VolumeSlider />
      <BarActions
        onLyrics={() => navigation.openLyrics()}
        onQueue={() => navigation.openQueue()}
        onOptions={() => setOptionsOpen(true)}
      />
      <PlayerOptionsSheets open={optionsOpen} onClose={() => setOptionsOpen(false)} />
    </>
  );
}

function useBarStyle() {
  const theme = useTheme();
  return [
    styles.bar,
    { backgroundColor: theme.color.surface1, borderTopColor: theme.color.border },
  ];
}

function usePlayerBarState() {
  const transport = usePlaybackTransport();
  const [optionsOpen, setOptionsOpen] = useState(false);
  const theme = useTheme();
  const navigation = usePlayerNavigation();
  const barStyle = useBarStyle();
  return { transport, optionsOpen, setOptionsOpen, theme, navigation, barStyle };
}

interface BarShellProps {
  state: ReturnType<typeof usePlayerBarState>;
  track: PlaybackTrack;
}

function BarShell({ state, track }: BarShellProps) {
  const { transport, theme, navigation, optionsOpen, setOptionsOpen, barStyle } = state;
  return (
    <View testID="player-bar" style={barStyle}>
      <BarHeader
        track={track}
        line={barStatus(transport, track)}
        onOpenPlayer={navigation.openPlayer}
      />
      <BarMiddle transport={transport} theme={theme} track={track} />
      <BarFooter
        transport={transport}
        navigation={navigation}
        optionsOpen={optionsOpen}
        setOptionsOpen={setOptionsOpen}
      />
    </View>
  );
}

export function PlayerBar() {
  const state = usePlayerBarState();
  const { track } = state.transport;
  if (!track) return <EmptyBar barStyle={state.barStyle} />;
  return <BarShell state={state} track={track} />;
}

const PLAYER_BAR_MIN_HEIGHT = 64;
const INFO_WIDTH = 160;

const styles = StyleSheet.create({
  bar: {
    flexDirection: 'row',
    alignItems: 'center',
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    gap: spacing.md,
    minHeight: PLAYER_BAR_MIN_HEIGHT,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
  },
  info: {
    width: INFO_WIDTH,
    gap: spacing['2xs'],
  },
  transport: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.xs,
  },
  scrubber: {
    flex: 1,
  },
});
