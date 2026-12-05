import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import type { PlaylistDetailResponse, PlaylistId } from '@shared/catalog';
import type { Navigator } from '@shared/navigation';
import { Screen, Skeleton, spacing, Button, Text } from '@shared/ui';
import { goBackOrToLibrary } from '@features/library/core/libraryRoutes';
import {
  useLoggedPlaylistDetailFailure,
  usePlaylistDetail,
} from '@features/library/view/usePlaylistDetail';
import { BackHeader } from '@features/library/view/BackHeader';
import {
  PlaylistDetailContent,
  type ContentProps,
} from '@features/library/view/PlaylistDetailContent';
import { apiFailureClassOf, describeError } from '@shared/failure';

interface ScreenQuery {
  playlist: PlaylistDetailResponse | undefined;
  isLoading: boolean;
  isRefetching: boolean;
  error: Error | null;
  refetch: () => void;
}

interface StatesProps {
  router: Navigator;
  playlistId: PlaylistId;
  state: ScreenQuery;
}

function HeroSkeleton(): ReactElement {
  return (
    <View style={styles.heroLoading}>
      <Skeleton width={160} height={160} radius={8} />
      <Skeleton width={200} height={20} />
      <Skeleton width={100} height={14} />
    </View>
  );
}

interface PlaylistDetailLoadingProps {
  onBack: () => void;
}

function PlaylistDetailLoading({ onBack }: PlaylistDetailLoadingProps): ReactElement {
  return (
    <Screen>
      <BackHeader onBack={onBack} />
      <HeroSkeleton />
    </Screen>
  );
}

function usePlaylistScreenQuery(playlistId: PlaylistId): ScreenQuery {
  const { data: playlist, isLoading, isRefetching, error, refetch } = usePlaylistDetail(playlistId);
  useLoggedPlaylistDetailFailure(playlistId, error);
  return { playlist, isLoading, isRefetching, error, refetch: () => void refetch() };
}

interface FailedProps {
  state: ScreenQuery;
  onBack: () => void;
  onLibrary: () => void;
}

function PlaylistDetailFailedView({ state, onBack, onLibrary }: FailedProps): ReactElement {
  const { error, refetch } = state;
  return (
    <Screen>
      <BackHeader onBack={onBack} />
      <PlaylistDetailFailure error={error} onRetry={refetch} onGoToLibrary={onLibrary} />
    </Screen>
  );
}

function loadedProps(props: StatesProps, playlist: PlaylistDetailResponse): ContentProps {
  const { router, playlistId, state } = props;
  return { playlistId, playlist, router, refreshing: state.isRefetching, onRefresh: state.refetch };
}

function PlaylistDetailStates(props: StatesProps): ReactElement {
  const { playlist, error, isLoading } = props.state;
  function goBack(): void {
    goBackOrToLibrary(props.router);
  }
  function onLibrary(): void {
    props.router.replace('/library');
  }
  if (isLoading) return <PlaylistDetailLoading onBack={goBack} />;
  if (error || !playlist) {
    return <PlaylistDetailFailedView state={props.state} onBack={goBack} onLibrary={onLibrary} />;
  }
  return <PlaylistDetailContent {...loadedProps(props, playlist)} />;
}

interface PlaylistDetailScreenProps {
  playlistId: PlaylistId;
  navigator: Navigator;
}

export function PlaylistDetailScreen({
  playlistId,
  navigator,
}: PlaylistDetailScreenProps): ReactElement {
  const state = usePlaylistScreenQuery(playlistId);
  return <PlaylistDetailStates router={navigator} playlistId={playlistId} state={state} />;
}

const styles = StyleSheet.create({
  heroLoading: {
    alignItems: 'center',
    gap: spacing.sm,
    paddingBottom: spacing.xl,
  },
});

interface PlaylistDetailFailureProps {
  error: unknown;
  onRetry: () => void;
  onGoToLibrary: () => void;
}

function PlaylistNotFound({
  onGoToLibrary,
}: Pick<PlaylistDetailFailureProps, 'onGoToLibrary'>): ReactElement {
  return (
    <View testID="playlist-detail-not-found" style={failureStyles.center}>
      <Text variant="title">Playlist not found</Text>
      <Button action="library.playlist.error.go_back" label="Go back" onPress={onGoToLibrary} />
    </View>
  );
}

type LoadErrorProps = Pick<PlaylistDetailFailureProps, 'error' | 'onRetry'>;

interface ErrorBodyProps {
  body: string;
}

function PlaylistErrorBody({ body }: ErrorBodyProps): ReactElement {
  return (
    <Text variant="label" tone="secondary" style={failureStyles.sub}>
      {body}
    </Text>
  );
}

function PlaylistRetryButton({ onRetry }: Pick<LoadErrorProps, 'onRetry'>): ReactElement {
  return (
    <Button
      action="library.playlist.error.retry"
      testID="playlist-detail-retry"
      label="Retry"
      onPress={onRetry}
    />
  );
}

function PlaylistLoadError({ error, onRetry }: LoadErrorProps): ReactElement {
  const { title, body } = describeError(error);
  return (
    <View testID="playlist-detail-error" style={failureStyles.center}>
      <Text variant="title">{title}</Text>
      <PlaylistErrorBody body={body} />
      <PlaylistRetryButton onRetry={onRetry} />
    </View>
  );
}

function PlaylistDetailFailure({
  error,
  onRetry,
  onGoToLibrary,
}: PlaylistDetailFailureProps): ReactElement {
  if (apiFailureClassOf(error) === 'not-found')
    return <PlaylistNotFound onGoToLibrary={onGoToLibrary} />;
  return <PlaylistLoadError error={error} onRetry={onRetry} />;
}

const failureStyles = StyleSheet.create({
  center: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: spacing.lg },
  sub: { textAlign: 'center', paddingHorizontal: spacing['2xl'] },
});
