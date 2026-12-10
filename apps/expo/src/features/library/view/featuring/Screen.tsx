import { apiFailureClassOf } from '@shared/failure';
import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { ChevronLeft } from 'lucide-react-native';
import { type Navigator } from '@shared/navigation';
import {
  asyncView,
  Button,
  Screen,
  Skeleton,
  Text,
  spacing,
  AsyncSection,
  ContextMenu,
  IconButton,
} from '@shared/ui';
import { featuringDetailRoute, goBackOrToLibrary } from '@features/library/core/library/routes';
import { useExploreArtist, type FeaturingParams } from '@features/library/view/featuring/useArtist';
import { useFeaturingTracks } from '@features/library/view/featuring/useTracks';
import { failureTail } from '@features/library/core/errors';
import { TracksList } from '@features/library/view/TracksList';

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

  const { artistName, linkIsIncomplete, query, rows, isEmpty, handlers, trackMenu } =
    useFeaturingTracks(params, router, detailPath);
  const { error, isLoading, isError, isRefetching, refetch } = query;
  const { explore, exploring } = useExploreArtist(router);

  function goBack(): void {
    goBackOrToLibrary(router);
  }
  const failure = apiFailureClassOf(error);
  const refresh = {
    refreshing: isRefetching,
    onRefresh: () => {
      void refetch();
    },
  };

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
            {artistName}
          </Text>
        </View>
      </View>

      <AsyncSection
        view={asyncView({ isLoading, isError, isEmpty })}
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
              Nothing in your library featuring {artistName} yet.
            </Text>
            <Button
              action="library.featuring.explore"
              testID="featuring-explore"
              label={exploring ? 'Searching…' : `Search for ${artistName}`}
              variant="ghost"
              loading={exploring}
              onPress={() => void explore(artistName, detailPath)}
            />
          </View>
        )}
      >
        <TracksList tracks={rows} emptyLabel="" refresh={refresh} {...handlers} />
      </AsyncSection>

      <ContextMenu
        visible={trackMenu.visible}
        anchor={trackMenu.anchor}
        items={trackMenu.items}
        onClose={trackMenu.onClose}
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
