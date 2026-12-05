import { useEffect, useRef, type ReactElement } from 'react';
import {
  FlatList,
  ScrollView,
  StyleSheet,
  View,
  type ListRenderItemInfo,
  type PressableProps,
} from 'react-native';
import { useNavigator } from '@shared/navigation';
import { withFeaturing } from '@shared/catalog';
import { usePlayback } from '@features/playback/view/usePlayback';
import { Text, Tappable, Skeleton, useReduceMotion, spacing, doubled } from '@shared/ui';
import { useLyrics } from '@features/playback/view/useLyrics';
import { activeLineIndex, _lyricsView } from '@features/playback/core/lyricsSync';
import {
  SheetHeader,
  SheetHeaderCenter,
  SheetHeaderTrailing,
  SheetScreen,
} from '@features/playback/view/SheetHeader';

const SCROLL_LEAD_PX = 140;
const SKELETON_LINE_COUNT = 6;
const SKELETON_SHORT_LINE_EVERY = 3;

type SyncedLine = NonNullable<ReturnType<typeof useLyrics>['data']>['synced_lines'][number];

export function LyricsSheet(): ReactElement {
  const navigator = useNavigator();
  const reduceMotion = useReduceMotion();
  const { track, positionMs, seekTo } = usePlayback();

  const query = useLyrics(track ? { title: track.title, artist: track.artist } : null);
  const synced = query.data?.synced_lines ?? Array.of<SyncedLine>();
  const plain = query.data?.plain ?? '';

  const view = _lyricsView({
    isLoading: query.isLoading,
    isError: query.isError,
    plain,
    syncedCount: synced.length,
  });

  const activeIndex = view === 'synced' ? activeLineIndex(synced, positionMs) : -1;

  const listRef = useRef<FlatList<SyncedLine> | null>(null);
  useEffect(() => {
    if (activeIndex < 0) return;
    listRef.current?.scrollToIndex({
      index: activeIndex,
      viewOffset: SCROLL_LEAD_PX,
      animated: !reduceMotion,
    });
  }, [activeIndex, reduceMotion]);

  function renderLine({ item, index }: ListRenderItemInfo<SyncedLine>): ReactElement {
    return <LyricLine line={item} index={index} active={index === activeIndex} onSeek={seekTo} />;
  }

  return (
    <SheetScreen testID="lyrics-sheet">
      <SheetHeader onClose={() => navigator.back()} closeLabel="Close lyrics">
        <SheetHeaderCenter>
          <Text variant="title" numberOfLines={1}>
            {track?.title ?? 'Lyrics'}
          </Text>
          {track ? (
            <Text variant="caption" tone="secondary" numberOfLines={1}>
              {withFeaturing(track.artist, track.featuredArtists)}
            </Text>
          ) : null}
        </SheetHeaderCenter>
        <SheetHeaderTrailing />
      </SheetHeader>

      {view === 'loading' ? (
        <View testID="lyrics-loading" style={styles.states}>
          {Array.from({ length: SKELETON_LINE_COUNT }, (_, i) => (
            <Skeleton
              key={i}
              width={i % SKELETON_SHORT_LINE_EVERY === 0 ? '60%' : '85%'}
              height={20}
              radius={4}
            />
          ))}
        </View>
      ) : null}

      {view === 'error' ? (
        <View testID="lyrics-error" style={styles.centered}>
          <Text variant="body" tone="secondary" style={styles.centeredText}>
            Couldn&apos;t load lyrics.
          </Text>
        </View>
      ) : null}

      {view === 'unavailable' ? (
        <View testID="lyrics-unavailable" style={styles.centered}>
          <Text variant="body" tone="secondary" style={styles.centeredText}>
            No lyrics for this track.
          </Text>
        </View>
      ) : null}

      {view === 'synced' ? (
        <FlatList
          testID="lyrics-synced"
          ref={listRef}
          data={synced}
          extraData={activeIndex}
          keyExtractor={(line, index) => `${line.milliseconds}-${index}`}
          showsVerticalScrollIndicator={false}
          contentContainerStyle={styles.content}
          onScrollToIndexFailed={(info) =>
            listRef.current?.scrollToOffset({
              offset: Math.max(0, info.averageItemLength * info.index - SCROLL_LEAD_PX),
              animated: !reduceMotion,
            })
          }
          renderItem={renderLine}
        />
      ) : null}

      {view === 'plain' ? (
        <ScrollView
          testID="lyrics-plain"
          showsVerticalScrollIndicator={false}
          contentContainerStyle={styles.content}
        >
          <Text variant="body" style={styles.plain}>
            {plain.trim()}
          </Text>
        </ScrollView>
      ) : null}

      {view === 'synced' || view === 'plain' ? <Credits query={query} /> : null}
    </SheetScreen>
  );
}

interface LyricLineProps {
  line: SyncedLine;
  index: number;
  active: boolean;
  onSeek: (ms: number) => void;
}

function lineProps({ line, index }: LyricLineProps): Omit<PressableProps, 'onPress'> {
  return {
    testID: `lyrics-line-${index}`,
    accessibilityRole: 'button',
    accessibilityLabel: line.line.length > 0 ? line.line : 'Instrumental',
    accessibilityHint: 'Seeks playback to this line',
    style: styles.line,
  };
}

function LyricLineText({ line, active }: Pick<LyricLineProps, 'line' | 'active'>): ReactElement {
  const tone = active ? 'primary' : 'tertiary';
  const style = active ? styles.activeLine : undefined;
  return (
    <Text variant="title" tone={tone} style={style}>
      {line.line.length > 0 ? line.line : '♪'}
    </Text>
  );
}

function LyricLine(props: LyricLineProps): ReactElement {
  return (
    <Tappable
      action="playback.lyrics.seek"
      onPress={() => props.onSeek(props.line.milliseconds)}
      {...lineProps(props)}
    >
      <LyricLineText line={props.line} active={props.active} />
    </Tappable>
  );
}

interface CreditsProps {
  query: ReturnType<typeof useLyrics>;
}

function Credits({ query }: CreditsProps): ReactElement | null {
  const writers = query.data?.writers ?? Array.of<string>();
  const copyright = query.data?.copyright ?? '';
  if (writers.length === 0 && copyright.length === 0) return null;
  return (
    <View testID="lyrics-credits" style={styles.credits}>
      {writers.length > 0 ? (
        <Text variant="caption" tone="tertiary">
          Written by {writers.join(', ')}
        </Text>
      ) : null}
      {copyright.length > 0 ? (
        <Text variant="caption" tone="tertiary">
          {copyright}
        </Text>
      ) : null}
    </View>
  );
}

const PLAIN_LYRICS_LINE_HEIGHT = 28;

const styles = StyleSheet.create({
  content: {
    paddingHorizontal: spacing['2xl'],
    paddingBottom: doubled(spacing['3xl']),
  },
  states: { paddingHorizontal: spacing['2xl'], gap: spacing.lg, paddingTop: spacing.xl },
  centered: { flex: 1, alignItems: 'center', justifyContent: 'center', padding: spacing['2xl'] },
  centeredText: { textAlign: 'center' },
  line: { paddingVertical: spacing.sm },
  activeLine: { opacity: 1 },
  plain: { lineHeight: PLAIN_LYRICS_LINE_HEIGHT },
  credits: {
    paddingHorizontal: spacing['2xl'],
    paddingVertical: spacing.lg,
    gap: spacing.xs,
  },
});
