import type { QueryClient } from '@tanstack/react-query';

import { warn } from '@shared/log';

import {
  ApiError,
  describeError,
  failureKindOf,
  RETRY_TAIL,
  type FailureKind,
} from '@shared/failure';
import type {
  AddTracksToPlaylistResponse,
  PlaylistId,
  RemoveTracksFromPlaylistResponse,
  TrackId,
  PlaylistDetailResponse,
  PlaylistResponse,
} from '@shared/catalog';
import { randomUuid } from '@shared/id';
import { countLabel, type ShowFailureAlert } from '@shared/ui';
import { playlistKeys, refetchWithoutEvent, type OptimisticMutationOptions } from '@shared/query';
import { guardedMutationOptions, type SessionLifecycle } from '@shared/session';
import type { PlaylistsPort } from '@features/library/ports/playlistsPorts';

interface AddTracksVariables {
  playlistId: PlaylistId;
  trackIds: readonly TrackId[];
}
interface CreateWithTracksVariables {
  name: string;
  trackIds: readonly TrackId[];
}
interface PlaylistList {
  items: readonly PlaylistResponse[];
}
interface PlaylistDetail {
  name: string;
  tracks: readonly { id: TrackId }[];
}
interface AlertContent {
  title: string;
  message: string;
}
interface CreatedInSession {
  playlist: PlaylistResponse;
  trackIds: readonly TrackId[];
  epoch: number;
}

type CreateWithTracksResult =
  | { playlist: PlaylistResponse; added: number; addFailed: false }
  | { playlist?: PlaylistResponse; added: 0; addFailed: true };

function alreadyThereMessage(skipped: number, playlistName: string | undefined): string {
  const where = playlistName != null ? `already in ${playlistName}` : 'already in the playlist';
  return skipped === 1 ? `One track was ${where}.` : `${skipped} tracks were ${where}.`;
}

function orphanedPlaylistMessage(requested: number): string {
  return requested === 1
    ? 'Playlist created, but the track could not be added. Try adding it manually.'
    : 'Playlist created, but the tracks could not be added. Try adding them manually.';
}

async function rollBackCreatedPlaylist(
  port: PlaylistsPort,
  playlist: PlaylistResponse,
): Promise<CreateWithTracksResult> {
  try {
    await port.deletePlaylist(playlist.id);
    return { added: 0, addFailed: true };
  } catch (error) {
    warn('[playlists] could not remove the empty playlist', error);
    return { playlist, added: 0, addFailed: true };
  }
}

function leftInPlace(playlist: PlaylistResponse): CreateWithTracksResult {
  return { playlist, added: 0, addFailed: true };
}

const REFUSAL_KINDS: ReadonlySet<FailureKind> = new Set([
  'unauthorized',
  'not-found',
  'rate-limited',
  'conflict',
  'limit-reached',
  'rejected',
]);

function isDefiniteRefusal(error: unknown): boolean {
  return error instanceof ApiError && REFUSAL_KINDS.has(failureKindOf(error));
}

function requestedTracksPresent(
  detail: PlaylistDetailResponse,
  trackIds: readonly TrackId[],
): number {
  const present = new Set(detail.tracks.map((track) => track.id));
  return new Set(trackIds.filter((id) => present.has(id))).size;
}

function resultFromPresent(playlist: PlaylistResponse, added: number): CreateWithTracksResult {
  return added > 0 ? { playlist, added, addFailed: false } : leftInPlace(playlist);
}

function rereadAfterUnclearAdd(
  port: PlaylistsPort,
  { playlist, trackIds }: CreatedInSession,
): Promise<CreateWithTracksResult> {
  return port
    .getPlaylist(playlist.id)
    .then((detail) => resultFromPresent(playlist, requestedTracksPresent(detail, trackIds)))
    .catch(() => leftInPlace(playlist));
}

function settleFailedAdd(
  session: SessionLifecycle,
  port: PlaylistsPort,
  created: CreatedInSession,
  error: unknown,
) {
  if (!session.isSameSession(created.epoch)) return leftInPlace(created.playlist);
  return isDefiniteRefusal(error)
    ? rollBackCreatedPlaylist(port, created.playlist)
    : rereadAfterUnclearAdd(port, created);
}

async function addCreatedTracks(
  port: PlaylistsPort,
  { playlist, trackIds }: CreatedInSession,
): Promise<CreateWithTracksResult> {
  const { added } = await port.addTracksToPlaylist(playlist.id, { track_ids: trackIds });
  return { playlist, added, addFailed: false };
}

async function fillCreatedPlaylist(
  session: SessionLifecycle,
  port: PlaylistsPort,
  created: CreatedInSession,
): Promise<CreateWithTracksResult> {
  if (!session.isSameSession(created.epoch)) return leftInPlace(created.playlist);
  return addCreatedTracks(port, created).catch((error: unknown) =>
    settleFailedAdd(session, port, created, error),
  );
}

interface CreateAttempt {
  identity: string;
  key: string;
}

export interface CreateKey {
  keyFor: (identity: string) => string;
  settle: () => void;
}

function attemptFor(previous: CreateAttempt | null, identity: string): CreateAttempt {
  return previous !== null && previous.identity === identity
    ? previous
    : { identity, key: randomUuid() };
}

export function createAttemptKeys(): CreateKey {
  let attempt: CreateAttempt | null = null;
  return {
    keyFor: (identity) => {
      attempt = attemptFor(attempt, identity);
      return attempt.key;
    },
    settle: () => {
      attempt = null;
    },
  };
}

function createIdentity({ name, trackIds }: CreateWithTracksVariables): string {
  return JSON.stringify([name, trackIds]);
}

async function createWithTracks(
  session: SessionLifecycle,
  port: PlaylistsPort,
  variables: CreateWithTracksVariables,
  createKey: CreateKey,
): Promise<CreateWithTracksResult> {
  const { name, trackIds } = variables;
  const epoch = session.currentSessionEpoch();
  const playlist = await port.createPlaylist({ name }, createKey.keyFor(createIdentity(variables)));
  createKey.settle();
  return fillCreatedPlaylist(session, port, { playlist, trackIds, epoch });
}

function failureAlert(error: Error, action: string) {
  const copy = describeError(error, action);
  return { title: copy.title, message: copy.body };
}

function alertCreateFailed(showFailure: ShowFailureAlert): () => void {
  return () => {
    showFailure({
      surface: 'playlist.create',
      title: 'Error',
      message: `Could not create the playlist. ${RETRY_TAIL}`,
    });
  };
}

function alertCreatedWithTracks(showFailure: ShowFailureAlert) {
  return (created: CreateWithTracksResult, { trackIds }: CreateWithTracksVariables) => {
    const alert = createWithTracksAlert(created, trackIds.length);
    if (alert !== null) showFailure({ surface: 'playlist.create_with_tracks', ...alert });
  };
}

function createWithTracksAlert(
  outcome: CreateWithTracksResult,
  requested: number,
): AlertContent | null {
  if (outcome.addFailed) {
    return outcome.playlist === undefined
      ? { title: 'Error', message: `Could not create the playlist. ${RETRY_TAIL}` }
      : { title: 'Note', message: orphanedPlaylistMessage(requested) };
  }
  const skipped = requested - outcome.added;
  if (skipped <= 0) return null;
  return { title: 'Note', message: alreadyThereMessage(skipped, outcome.playlist.name) };
}

function reinsertTracks<T extends { id: TrackId }>(
  current: readonly T[],
  previous: readonly T[],
  removed: ReadonlySet<TrackId>,
): T[] {
  const present = new Set(current.map((t) => t.id));
  const tracks = [...current];
  previous.forEach((track, index) => {
    if (removed.has(track.id) && !present.has(track.id)) tracks.splice(index, 0, track);
  });
  return tracks;
}

export function createPlaylistMutation(
  session: SessionLifecycle,
  port: PlaylistsPort,
  createKey: CreateKey,
  showFailure: ShowFailureAlert,
) {
  return {
    action: 'playlist.create',
    ...guardedMutationOptions(session, {
      mutationFn: async (name: string) => {
        const playlist = await port.createPlaylist({ name }, createKey.keyFor(name));
        createKey.settle();
        return playlist;
      },
      onError: alertCreateFailed(showFailure),
    }),
  };
}

export function createPlaylistWithTracksMutation(
  session: SessionLifecycle,
  port: PlaylistsPort,
  createKey: CreateKey,
  showFailure: ShowFailureAlert,
) {
  return {
    action: 'playlist.create_with_tracks',
    ...guardedMutationOptions(session, {
      mutationFn: (variables: CreateWithTracksVariables) =>
        createWithTracks(session, port, variables, createKey),
      onSuccess: alertCreatedWithTracks(showFailure),
      onError: alertCreateFailed(showFailure),
    }),
  };
}

export function addTracksMutation(
  port: PlaylistsPort,
  queryClient: QueryClient,
  showFailure: ShowFailureAlert,
): OptimisticMutationOptions<AddTracksToPlaylistResponse, AddTracksVariables, PlaylistList> {
  return {
    action: 'playlist.add_tracks',
    queryKey: playlistKeys.list,
    mutationFn: ({ playlistId, trackIds }: AddTracksVariables) =>
      port.addTracksToPlaylist(playlistId, { track_ids: trackIds }),
    applyOptimistic: (previous, { playlistId, trackIds }) => ({
      ...previous,
      items: previous.items.map((p) =>
        p.id === playlistId ? { ...p, track_count: p.track_count + trackIds.length } : p,
      ),
    }),
    revertOptimistic: (current, { playlistId, trackIds }, previous) => {
      const before = previous.items.find((p) => p.id === playlistId)?.track_count;
      if (before === undefined) return current;
      const bumped = before + trackIds.length;
      return {
        ...current,
        items: current.items.map((p) =>
          p.id === playlistId && p.track_count === bumped ? { ...p, track_count: before } : p,
        ),
      };
    },
    onSuccess: (outcome, { playlistId, trackIds }) => {
      if (outcome.added < trackIds.length) {
        refetchWithoutEvent(queryClient, [playlistKeys.list]);
        const name = queryClient
          .getQueryData<PlaylistList>(playlistKeys.list)
          ?.items.find((p) => p.id === playlistId)?.name;
        showFailure({
          surface: 'playlist.add_tracks.already_there',
          title: 'Note',
          message: alreadyThereMessage(trackIds.length - outcome.added, name),
        });
      }
    },
    alertOnError: ({ trackIds }, error) =>
      failureAlert(error, `add the ${countLabel(trackIds.length, 'track')} to the playlist`),
  };
}

export function renamePlaylistMutation(
  port: PlaylistsPort,
  playlistId: PlaylistId,
): OptimisticMutationOptions<PlaylistResponse, string, PlaylistDetail> {
  return {
    action: 'playlist.rename',
    queryKey: playlistKeys.detail(playlistId),
    mutationFn: (name: string) => port.renamePlaylist(playlistId, name),
    applyOptimistic: (previous, name) => ({ ...previous, name }),
    revertOptimistic: (current, name, previous) =>
      current.name === name ? { ...current, name: previous.name } : current,
    alertOnError: (_name, error) => failureAlert(error, 'rename the playlist'),
  };
}

function alertDeleteFailed(showFailure: ShowFailureAlert): () => void {
  return () => {
    showFailure({
      surface: 'playlist.delete',
      title: 'Delete failed',
      message: `Could not delete the playlist. ${RETRY_TAIL}`,
    });
  };
}

export function deletePlaylistMutation(
  session: SessionLifecycle,
  port: PlaylistsPort,
  playlistId: PlaylistId,
  showFailure: ShowFailureAlert,
) {
  return {
    action: 'playlist.delete',
    ...guardedMutationOptions(session, {
      mutationFn: () => port.deletePlaylist(playlistId),
      onError: alertDeleteFailed(showFailure),
    }),
  };
}

export function removeTracksMutation(
  port: PlaylistsPort,
  playlistId: PlaylistId,
): OptimisticMutationOptions<RemoveTracksFromPlaylistResponse, readonly TrackId[], PlaylistDetail> {
  return {
    action: 'playlist.remove_tracks',
    queryKey: playlistKeys.detail(playlistId),
    mutationFn: (trackIds: readonly TrackId[]) =>
      port.removeTracksFromPlaylist(playlistId, { track_ids: trackIds }),
    applyOptimistic: (previous, trackIds) => {
      const removing = new Set(trackIds);
      return { ...previous, tracks: previous.tracks.filter((t) => !removing.has(t.id)) };
    },
    revertOptimistic: (current, trackIds, previous) => ({
      ...current,
      tracks: reinsertTracks(current.tracks, previous.tracks, new Set(trackIds)),
    }),
    alertOnError: (trackIds, error) =>
      failureAlert(error, `remove the ${countLabel(trackIds.length, 'track')}`),
  };
}
