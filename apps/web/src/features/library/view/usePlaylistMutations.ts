import { libraryKeys } from '@features/library/core/queries';
import type { AddOutcome, CreatedPlaylist, Playlist } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import type { ActionName } from '@shared/telemetry';
import {
  beginPlaylistChangeRequested,
  endPlaylistChangeFinished,
  enumOf,
  PLAYLIST_CHANGE_REQUESTED_KIND,
  playlistFailureOf,
  recordEnded,
  useTelemetry,
} from '@shared/telemetry';
import type { FailedText } from '@shared/ui';
import { failureReason } from '@shared/ui';
import type { UseMutationResult } from '@tanstack/react-query';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useRef } from 'react';

interface Attempt {
  readonly name: string;
  readonly key: string;
}

export interface CreateRequest {
  readonly name: string;
  readonly trackIds: readonly string[];
}

export interface AddRequest {
  readonly playlistId: string;
  readonly trackIds: readonly string[];
}

export interface RenameRequest {
  readonly playlistId: string;
  readonly name: string;
}

export interface Control<Request, Reply> {
  readonly run: (request: Request, onDone: (reply: Reply) => void) => void;
  readonly busy: boolean;
  readonly failure: string | null;
  readonly reset: () => void;
}

interface ChangeEnds {
  readonly succeeded: () => void;
  readonly failed: (error: unknown) => void;
}

function useChangeTracker(action: ActionName, kind: string): () => ChangeEnds | undefined {
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  const sending = useRef(false);
  return () => {
    if (sending.current) return undefined;
    sending.current = true;
    const started = beginPlaylistChangeRequested(telemetry.journeyEnv, {
      kind: enumOf(PLAYLIST_CHANGE_REQUESTED_KIND, kind),
    });
    telemetry.record(started.event);
    perform(action);
    return {
      succeeded: () => {
        sending.current = false;
        recordEnded(telemetry, endPlaylistChangeFinished(started.journey, { succeeded: true }));
      },
      failed: (error) => {
        sending.current = false;
        recordEnded(
          telemetry,
          endPlaylistChangeFinished(started.journey, {
            succeeded: false,
            failure_code: playlistFailureOf(error),
          }),
        );
      },
    };
  };
}

function controlOf<Request, Reply>(
  mutation: UseMutationResult<Reply, Error, Request>,
  failed: FailedText,
  onAct: () => ChangeEnds | undefined,
): Control<Request, Reply> {
  return {
    run: (request, onDone) => {
      const ends = onAct();
      if (ends === undefined) return;
      mutation.mutate(request, {
        onSuccess: (reply) => {
          ends.succeeded();
          onDone(reply);
        },
        onError: ends.failed,
      });
    },
    busy: mutation.isPending,
    failure: mutation.isError
      ? failed({ reason: failureReason(failureKindOf(mutation.error)) })
      : null,
    reset: mutation.reset,
  };
}

function useRefreshLibrary(): () => Promise<void> {
  const client = useQueryClient();
  return () => client.invalidateQueries({ queryKey: libraryKeys.all });
}

export function useCreatePlaylist(): Control<CreateRequest, CreatedPlaylist> {
  const { playlists, newKey } = useLibraryPorts();
  const refresh = useRefreshLibrary();
  const track = useChangeTracker('playlists.create', 'create');
  const attempt = useRef<Attempt | null>(null);

  function keyFor(name: string): string {
    if (attempt.current?.name !== name) attempt.current = { name, key: newKey() };
    return attempt.current.key;
  }

  const mutation = useMutation({
    mutationFn: async ({ name, trackIds }: CreateRequest): Promise<CreatedPlaylist> => {
      const playlist = await playlists.create(name, keyFor(name));
      attempt.current = null;
      if (trackIds.length === 0) return { playlist, outcome: null, addFailed: false };
      try {
        return {
          playlist,
          outcome: await playlists.addTracks(playlist.id, trackIds),
          addFailed: false,
        };
      } catch (error) {
        warn('[library] filling a new playlist failed', error);
        return { playlist, outcome: null, addFailed: true };
      }
    },
    onSettled: refresh,
  });
  return controlOf(mutation, strings.library.playlist.new.failed, track);
}

export function useAddToPlaylist(): Control<AddRequest, AddOutcome> {
  const { playlists } = useLibraryPorts();
  const refresh = useRefreshLibrary();
  const track = useChangeTracker('playlists.track.add', 'add');
  const mutation = useMutation({
    mutationFn: ({ playlistId, trackIds }: AddRequest) => playlists.addTracks(playlistId, trackIds),
    onSettled: refresh,
  });
  return controlOf(mutation, strings.library.addToPlaylist.failed, track);
}

export interface ReorderRequest {
  readonly playlistId: string;
  readonly trackIds: readonly string[];
}

export function useReorderPlaylist(name: string): Control<ReorderRequest, void> {
  const { playlists } = useLibraryPorts();
  const refresh = useRefreshLibrary();
  const track = useChangeTracker('playlists.track.reorder', 'reorder');
  const mutation = useMutation({
    mutationFn: ({ playlistId, trackIds }: ReorderRequest) =>
      playlists.reorder(playlistId, trackIds),
    onSettled: refresh,
  });
  return controlOf(
    mutation,
    ({ reason }) => strings.library.playlist.reorder.failed({ name, reason }),
    track,
  );
}

export function useRenamePlaylist(): Control<RenameRequest, Playlist> {
  const { playlists } = useLibraryPorts();
  const refresh = useRefreshLibrary();
  const track = useChangeTracker('playlists.rename', 'rename');
  const mutation = useMutation({
    mutationFn: ({ playlistId, name }: RenameRequest) => playlists.rename(playlistId, name),
    onSettled: refresh,
  });
  return controlOf(mutation, strings.library.playlist.rename.failed, track);
}

export function useDeletePlaylist(): Control<string, void> {
  const { playlists } = useLibraryPorts();
  const refresh = useRefreshLibrary();
  const client = useQueryClient();
  const track = useChangeTracker('playlists.delete', 'delete');
  const mutation = useMutation({
    mutationFn: (playlistId: string) => playlists.remove(playlistId),
    onSuccess: (_reply, playlistId) => {
      client.removeQueries({ queryKey: libraryKeys.playlist(playlistId) });
    },
    onSettled: refresh,
  });
  return controlOf(mutation, strings.library.playlist.delete.failed, track);
}
