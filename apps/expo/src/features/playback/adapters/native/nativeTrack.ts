import TrackPlayer, { type AddTrack } from 'react-native-track-player';

import type { ResolvedAudio } from '@features/playback/core/media';
import {
  type PlaybackTrack,
  type TrackId,
  parseTrackKey,
  trackKey,
  type TrackKey,
  isPlayablePreviewUrl,
} from '@shared/catalog';
import { classifyPlaybackFailure, warnPlayback } from '@features/playback/core/errors';
import { recordPresignFailed, recordPresignOk } from '@features/playback/core/playbackHealth';
import { libraryTrackId } from '@features/playback/core/playerStatus';
import { MAX_PRESIGN } from '@features/playback/core/presignWindow';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { ContractError } from '@shared/failure';

function playablePreviewUrl(previewUrl: string): string {
  if (!isPlayablePreviewUrl(previewUrl)) throw new ContractError('PreviewUrl', 'not an https url');
  return previewUrl;
}

interface NativeTrackOptions {
  streamUrl?: string | undefined;
  headers?: Record<string, string> | undefined;
}

function noHeaders(): Record<string, string> {
  return Object.fromEntries(new Map<string, string>());
}

export function toNativeTrack(
  session: NativeSession,
  track: PlaybackTrack,
  opts: NativeTrackOptions = {},
): AddTrack {
  const { port, artworkPlaceholderUri } = session;
  const base = {
    id: trackKey(track),
    title: track.title,
    artist: track.artist,
    artwork: track.artworkUrl ?? artworkPlaceholderUri(),
  };
  if (opts.streamUrl !== undefined && opts.streamUrl !== '')
    return { ...base, url: opts.streamUrl };
  if (track.source.kind === 'preview') {
    return { ...base, url: playablePreviewUrl(track.source.previewUrl) };
  }
  return {
    ...base,
    url: port.audioStreamUrl(track.source.trackId),
    headers: opts.headers ?? noHeaders(),
  };
}

export function activeNativeTrackId(): Promise<TrackKey | undefined> {
  return TrackPlayer.getActiveTrack().then(
    (active) => parseTrackKey(active?.id) ?? undefined,
    () => undefined,
  );
}

function headersFor(
  session: NativeSession,
  tracks: readonly PlaybackTrack[],
): Promise<Record<string, string>> {
  const { port } = session;
  const needsAuth = tracks.some((t) => t.source.kind === 'library');
  return needsAuth ? port.audioRequestHeaders() : Promise.resolve({});
}

interface ResolvedUrls {
  urls: Map<TrackId, ResolvedAudio>;
  denied: boolean;
  presigned: boolean;
}

function libraryIdsToSign(tracks: readonly PlaybackTrack[]): TrackId[] {
  const ids: TrackId[] = [];
  for (const t of tracks) {
    const id = libraryTrackId(t);
    if (id !== undefined) ids.push(id);
    if (ids.length >= MAX_PRESIGN) break;
  }
  return ids;
}

function presignFailed(
  session: NativeSession,
  ids: readonly TrackId[],
  err: unknown,
): ResolvedUrls {
  const { stores } = session;
  warnPlayback('presign failed', { trackIds: ids }, err);
  recordPresignFailed(stores.health);
  return { urls: new Map(), denied: classifyPlaybackFailure(err) === 'auth', presigned: false };
}

async function fetchResolvedUrls(
  session: NativeSession,
  ids: readonly TrackId[],
): Promise<ResolvedUrls> {
  const { port, stores, playStart } = session;
  try {
    const resolved = await port.fetchAudioUrls(ids);
    playStart.noteUrlsResolved();
    recordPresignOk(stores.health);
    return { urls: new Map(resolved.map((r) => [r.trackId, r])), denied: false, presigned: true };
  } catch (err) {
    return presignFailed(session, ids, err);
  }
}

async function resolveLibraryUrls(
  session: NativeSession,
  tracks: readonly PlaybackTrack[],
): Promise<ResolvedUrls> {
  const ids = libraryIdsToSign(tracks);
  if (ids.length === 0) return { urls: new Map(), denied: false, presigned: true };
  return fetchResolvedUrls(session, ids);
}

function pinnedFile(
  session: NativeSession,
  track: PlaybackTrack,
  resolved: ResolvedUrls,
): string | undefined {
  if (track.source.kind !== 'library' || resolved.denied) return undefined;
  const { port } = session;
  return port.pinnedUri(track.source.trackId, resolved.urls.get(track.source.trackId)?.version);
}

function signedUrl(
  session: NativeSession,
  track: PlaybackTrack,
  resolved: ResolvedUrls,
): string | undefined {
  if (track.source.kind !== 'library' || resolved.denied) return undefined;
  return pinnedFile(session, track, resolved) ?? resolved.urls.get(track.source.trackId)?.url;
}

interface NativeTrackBuild {
  build: (track: PlaybackTrack) => AddTrack;
  isPinned: (track: PlaybackTrack) => boolean;
  presigned: boolean;
}

export async function nativeTrackBuilder(
  session: NativeSession,
  signFor: readonly PlaybackTrack[],
  headersForTracks: readonly PlaybackTrack[] = signFor,
): Promise<NativeTrackBuild> {
  const [headers, resolved] = await Promise.all([
    headersFor(session, headersForTracks),
    resolveLibraryUrls(session, signFor),
  ]);
  return {
    build: (track) =>
      toNativeTrack(session, track, { streamUrl: signedUrl(session, track, resolved), headers }),
    isPinned: (track) => pinnedFile(session, track, resolved) !== undefined,
    presigned: resolved.presigned,
  };
}
