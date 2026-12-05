import {
  useLibraryPlayback,
  useLibraryPort,
  useLibraryQueuePlayback,
} from '@features/library/view/LibraryProvider';
import { apiFailureClassOf } from '@shared/failure';
import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { ChevronLeft } from 'lucide-react-native';
import {
  type FeaturedArtist,
  type TrackResponse,
  trackToDiscoveryResult,
  playingLibraryTrackId,
  buildPlayableQueue,
} from '@shared/catalog';
import { useDetailHandoffs, type Navigator } from '@shared/navigation';
import {
  asyncView,
  Button,
  Screen,
  Skeleton,
  Text,
  spacing,
  AsyncSection,
  ContextMenu,
  type ContextMenuItem,
  IconButton,
} from '@shared/ui';
import { featuringDetailRoute, goBackOrToLibrary } from '@features/library/core/libraryRoutes';
import { useDeleteTrack } from '@features/library/view/useDeleteTracks';
import {
  useExploreArtist,
  parseDeezerIdParam,
  parseStringParam,
  useTracksFeaturing,
} from '@features/library/view/useFeaturing';
import { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import { useTrackMenu } from '@features/library/view/useTrackMenu';
import { failureTail } from '@features/library/core/errors';
import { TracksList } from '@features/library/view/TracksList';

const NO_TRACKS: readonly TrackResponse[] = [];
const NO_MENU_ITEMS: readonly ContextMenuItem[] = [];

interface FeaturingParams {
  name?: string | readonly string[] | undefined;
  mbid?: string | readonly string[] | undefined;
  deezer_id?: string | undefined;
}

interface FeaturingScreenProps {
  params: FeaturingParams;
  segments: readonly string[];
  navigator: Navigator;
}

export function FeaturingScreen({
  params,
  segments,
  navigator: router,
}: FeaturingScreenProps): ReactElement {
  const detailPath = featuringDetailRoute(segments);

  const fa: FeaturedArtist = {
    name: parseStringParam(params.name) ?? '',
    mbid: parseStringParam(params.mbid),
    deezer_id: parseDeezerIdParam(params.deezer_id),
  };
  const linkIsIncomplete = fa.name === '' && fa.mbid === null && fa.deezer_id === null;

  const {
    data: featuring,
    error,
    isLoading,
    isError,
    isRefetching,
    refetch,
  } = useTracksFeaturing(fa);
  const deleteMutation = useDeleteTrack();
  const { showFailure } = useLibraryPort();
  const retryMutation = useRetryAcquisition('featuring');
  const playingId = playingLibraryTrackId(useLibraryPlayback());
  const queue = useLibraryQueuePlayback();
  const { explore, exploring } = useExploreArtist(router);
  const handoffs = useDetailHandoffs();

  function goBack(): void {
    goBackOrToLibrary(router);
  }
  const tracks = featuring === undefined ? NO_TRACKS : featuring.items;
  const failure = apiFailureClassOf(error);
  const refresh = {
    refreshing: isRefetching,
    onRefresh: () => {
      void refetch();
    },
  };

  function openTrackDetail(track: TrackResponse): void {
    router.push(handoffs.href(detailPath, trackToDiscoveryResult(track)));
  }

  const menu = useTrackMenu({
    queue,
    onViewDetails: openTrackDetail,
    trackDanger: (track) => ({
      label: 'Remove from Library',
      onPress: () => deleteMutation.mutate(track.id),
    }),
    showFailure,
  });

  if (linkIsIncomplete) {
    return (
      <Screen>
        <View style={styles.header}>
          <IconButton
            action="library.featuring.back"
            icon={ChevronLeft}
            size={24}
            onPress={goBack}
            accessibilityLabel="Back"
          />
        </View>
        <View style={styles.centered}>
          <Text variant="body" tone="secondary" style={styles.emptyText}>
            This link is incomplete, so there is no artist to show.
          </Text>
        </View>
      </Screen>
    );
  }

  return (
    <Screen>
      <View style={styles.header}>
        <IconButton
          action="library.featuring.back"
          icon={ChevronLeft}
          size={24}
          onPress={goBack}
          accessibilityLabel="Back"
        />
        <View style={styles.headerText}>
          <Text variant="caption" tone="tertiary">
            Featuring
          </Text>
          <Text variant="title" numberOfLines={1}>
            {fa.name}
          </Text>
        </View>
      </View>

      <AsyncSection
        view={asyncView({ isLoading, isError, isEmpty: tracks.length === 0 })}
        skeleton={() => (
          <View style={styles.list}>
            <Skeleton height={56} />
            <Skeleton height={56} />
            <Skeleton height={56} />
          </View>
        )}
        error={() => (
          <View style={styles.centered}>
            <Text variant="body" tone="secondary">
              {failure === 'auth'
                ? `Couldn't load tracks. ${failureTail(failure)}`
                : "Couldn't load tracks."}
            </Text>
            <Text variant="label" tone="accent" onPress={() => void refetch()} style={styles.retry}>
              Retry
            </Text>
          </View>
        )}
        empty={() => (
          <View style={styles.centered}>
            <Text variant="body" tone="secondary" style={styles.emptyText}>
              Nothing in your library featuring {fa.name} yet.
            </Text>
            <Button
              action="library.featuring.explore"
              testID="featuring-explore"
              label={exploring ? 'Searching…' : `Search for ${fa.name}`}
              variant="ghost"
              loading={exploring}
              onPress={() => void explore(fa.name, detailPath)}
            />
          </View>
        )}
      >
        <TracksList
          tracks={tracks}
          emptyLabel=""
          refresh={refresh}
          onPlay={(track) => {
            const { playable, startIndex } = buildPlayableQueue(tracks, track.id);
            queue.playFromList(playable, startIndex, { kind: 'library' });
          }}
          onPress={openTrackDetail}
          onMore={menu.onTrackMore}
          onRetry={(track) => retryMutation.mutate(track.id)}
          isRetrying={retryMutation.isInFlight}
          isPlaying={(id) => id === playingId}
        />
      </AsyncSection>

      <ContextMenu
        visible={menu.trackAction != null}
        anchor={menu.trackAction?.anchor}
        items={
          menu.trackAction != null ? menu.trackMenuItems(menu.trackAction.track) : NO_MENU_ITEMS
        }
        onClose={menu.closeTrackMenu}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    paddingBottom: spacing.md,
  },
  headerText: { flex: 1 },
  list: { gap: spacing.sm, paddingTop: spacing.md },
  centered: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.md,
    padding: spacing.xl,
  },
  emptyText: { textAlign: 'center' },
  retry: { paddingTop: spacing.sm },
});
