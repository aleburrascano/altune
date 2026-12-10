import type { ReactElement } from 'react';
import { StyleSheet, View, type StyleProp, type TextStyle } from 'react-native';
import {
  type MenuAnchor,
  Tappable,
  formatDuration,
  Text,
  useWideWebLayout,
  useTheme,
  type Theme,
  Artwork,
} from '@shared/ui';
import { usePinnedStatus } from '@features/library/view/library/useOffline';
import { LibraryRowDetails } from '@features/library/view/library/row/Details';
import { LibraryRowFailure } from '@features/library/view/library/row/Failure';
import {
  LibraryRowMoreButton,
  LibraryRowPinnedIcon,
} from '@features/library/view/library/row/Accessories';
import { LibraryRowPlayback } from '@features/library/view/library/row/Playback';
import { LibraryRowSelection } from '@features/library/view/library/row/Selection';
import { libraryRowAccessibilityLabel } from '@features/library/core/library/rowLabels';
import { libraryRowWideStyle, WIDE_TRACK_COLUMNS } from '@features/library/view/library/row/style';
import type { TrackRowData } from '@features/library/core/library/rows';
import { isFailed, isReady } from '@shared/catalog';

interface WideRowProps {
  track: TrackRowData;
  a11yLabel: string;
  pinned: ReturnType<typeof usePinnedStatus>;
  onPlay?: (() => void) | undefined;
  onPress: () => void;
  onMore: (anchor: MenuAnchor) => void;
  onRetry?: (() => void) | undefined;
  retrying: boolean;
  isPlaying: boolean;
  onLongPress?: (() => void) | undefined;
}

function wideDuration(track: TrackRowData): string {
  if (track.durationSeconds == null || track.durationSeconds <= 0) return '';
  return formatDuration(track.durationSeconds);
}

function playTrackHandler(
  track: TrackRowData,
  onPlay: (() => void) | undefined,
  onPress: () => void,
) {
  return () => {
    if (isReady(track.status) && onPlay) onPlay();
    else onPress();
  };
}

interface WideTitleProps {
  text: string;
  playing: boolean;
}

function WideTitle({ text, playing }: WideTitleProps): ReactElement {
  return (
    <Text
      variant="bodyStrong"
      tone={playing ? 'accent' : 'primary'}
      numberOfLines={1}
      style={wideStyles.title}
    >
      {text}
    </Text>
  );
}

interface WideLabelProps {
  text: string;
  style: StyleProp<TextStyle>;
}

function WideLabel({ text, style }: WideLabelProps): ReactElement {
  return (
    <Text variant="label" tone="secondary" numberOfLines={1} style={style}>
      {text}
    </Text>
  );
}

interface WideDurationProps {
  track: TrackRowData;
}

function WideDuration({ track }: WideDurationProps): ReactElement {
  return (
    <Text variant="caption" tone="tertiary" style={wideStyles.duration}>
      {wideDuration(track)}
    </Text>
  );
}

interface WideRowIdentityProps {
  track: TrackRowData;
  isPlaying: boolean;
}

function WideRowIdentity({ track, isPlaying }: WideRowIdentityProps): ReactElement {
  return (
    <>
      <Artwork uri={track.artworkUrl} size={48} radius={6} accessibilityLabel="Album art" />
      <WideTitle text={track.title} playing={isPlaying} />
      <WideLabel text={track.artist} style={wideStyles.artist} />
      <WideLabel text={track.album ?? ''} style={wideStyles.album} />
    </>
  );
}

interface WideRowFailureProps {
  track: TrackRowData;
  retrying: boolean;
  onRetry: (() => void) | undefined;
}

function WideRowFailure(props: WideRowFailureProps): ReactElement | null {
  if (!isFailed(props.track.status)) return null;
  return (
    <LibraryRowFailure track={props.track} retrying={props.retrying} onRetry={props.onRetry} />
  );
}

interface WideStatusProps {
  track: TrackRowData;
  pinned: ReturnType<typeof usePinnedStatus>;
  retrying: boolean;
  onRetry?: (() => void) | undefined;
  onMore: (anchor: MenuAnchor) => void;
}

function WideRowStatus(props: WideStatusProps): ReactElement {
  const { track, pinned, retrying, onRetry, onMore } = props;
  return (
    <View style={wideStyles.status}>
      <LibraryRowPinnedIcon trackId={track.id} status={pinned} />
      <WideRowFailure track={track} retrying={retrying} onRetry={onRetry} />
      <LibraryRowMoreButton trackId={track.id} title={track.title} onMore={onMore} />
    </View>
  );
}

function wideRowPressableProps(props: WideRowProps, theme: Theme) {
  return {
    testID: `library-row-${props.track.id}`,
    onPress: playTrackHandler(props.track, props.onPlay, props.onPress),
    ...(props.onLongPress != null ? { onLongPress: props.onLongPress } : undefined),
    accessibilityRole: 'button' as const,
    accessibilityLabel: props.a11yLabel,
    style: libraryRowWideStyle(theme, props.isPlaying),
  };
}

function LibraryRowWide(props: WideRowProps): ReactElement {
  const theme = useTheme();
  return (
    <Tappable
      action="library.row.open"
      trackId={props.track.id}
      {...wideRowPressableProps(props, theme)}
    >
      <WideRowIdentity track={props.track} isPlaying={props.isPlaying} />
      <WideDuration track={props.track} />
      <WideRowStatus {...props} />
    </Tappable>
  );
}

const wideStyles = StyleSheet.create({
  title: { flex: 3 },
  artist: { flex: 2 },
  album: { flex: 2 },
  duration: { width: WIDE_TRACK_COLUMNS.duration, textAlign: 'right' },
  status: {
    width: WIDE_TRACK_COLUMNS.status,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'flex-end',
  },
});

interface LibraryRowProps {
  track: TrackRowData;
  onPlay?: () => void;
  onPress: () => void;
  onMore: (anchor: MenuAnchor) => void;
  onRetry?: (() => void) | undefined;
  retrying?: boolean;
  isPlaying?: boolean;
  selectable?: { selected: boolean; onToggle: () => void } | undefined;
  onLongPress?: (() => void) | undefined;
}

export function LibraryRow({
  track,
  onPlay,
  onPress,
  onMore,
  onRetry,
  retrying,
  isPlaying,
  selectable,
  onLongPress,
}: LibraryRowProps): ReactElement {
  const pinned = usePinnedStatus(track.id);
  const isRetrying = retrying === true;
  const isWide = useWideWebLayout();
  const a11yLabel = libraryRowAccessibilityLabel({
    track,
    retrying: isRetrying,
    canRetry: onRetry != null,
    pinned,
  });
  const details = (
    <LibraryRowDetails
      track={track}
      isPlaying={isPlaying === true}
      retrying={isRetrying}
      onRetry={onRetry}
    />
  );

  if (selectable == null && isWide) {
    return (
      <LibraryRowWide
        track={track}
        a11yLabel={a11yLabel}
        pinned={pinned}
        onPlay={onPlay}
        onPress={onPress}
        onMore={onMore}
        onRetry={onRetry}
        retrying={isRetrying}
        isPlaying={isPlaying === true}
        onLongPress={onLongPress}
      />
    );
  }

  if (selectable != null) {
    return (
      <LibraryRowSelection
        track={track}
        a11yLabel={a11yLabel}
        selected={selectable.selected}
        onToggle={selectable.onToggle}
        onLongPress={onLongPress}
      >
        {details}
      </LibraryRowSelection>
    );
  }

  return (
    <LibraryRowPlayback
      track={track}
      a11yLabel={a11yLabel}
      pinned={pinned}
      onPlay={onPlay}
      onPress={onPress}
      onMore={onMore}
      onLongPress={onLongPress}
    >
      {details}
    </LibraryRowPlayback>
  );
}
