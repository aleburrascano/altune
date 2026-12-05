import TrackPlayer, { Event, State, type Progress } from 'react-native-track-player';

import type { PlaybackTrack } from '@shared/catalog';
import type { QueueSource, QueueStoreAccess } from '@features/playback/core/queueTypes';
import type { SessionLifecycle } from '@shared/session';
import { warn } from '@shared/log';
import { withDeadline } from '@shared/timing';

import type { WidgetBridge } from '@features/playback/ports/ports';

const COVER_FILE_NAME = 'cover.jpg';

interface CoverState {
  artworkUrl: string;
  written: boolean;
}

interface PlayerStatus {
  isPlaying: boolean;
  positionSec: number;
  durationSec: number;
}

const IDLE_PLAYER: PlayerStatus = { isPlaying: false, positionSec: 0, durationSec: 0 };

const SIGNED_OUT = { signedIn: false };
const SIGNED_OUT_JSON = JSON.stringify(SIGNED_OUT);

const COVER_TIMEOUT_MS = 15_000;

class CoverWriteTimeoutError extends Error {
  override readonly name = 'CoverWriteTimeoutError';
}

export function createWidgetSnapshotPublisher(
  widget: WidgetBridge,
  queue: QueueStoreAccess,
  lifecycle: SessionLifecycle,
): () => () => void {
  return () => {
    const publisher = new SnapshotPublisher(widget, queue, lifecycle);
    const unsubscribes = publisher.subscribe();
    publisher.request();
    return () => {
      publisher.stop();
      unsubscribes.forEach((unsubscribe) => unsubscribe());
    };
  };
}

class SnapshotPublisher {
  constructor(
    private readonly widget: WidgetBridge,
    private readonly queue: QueueStoreAccess,
    private readonly lifecycle: SessionLifecycle,
  ) {}

  private stopped = false;
  private lastWrittenJson: string | null = null;
  private cover: CoverState | null = null;
  private coverWrites: Promise<unknown> = Promise.resolve();
  private readonly stopController = new AbortController();
  private running = false;
  private requested = false;

  readonly request = (): void => {
    if (this.stopped) return;
    this.requested = true;
    if (this.running) return;
    this.running = true;
    void this.publishWhileRequested();
  };

  readonly clear = (): void => {
    this.cover = null;
    this.writeIfChanged(SIGNED_OUT_JSON);
  };

  subscribe(): (() => void)[] {
    const playbackState = TrackPlayer.addEventListener(Event.PlaybackState, this.request);
    return [
      this.queue.subscribe(this.request),
      () => {
        playbackState.remove();
      },
      this.lifecycle.onIdentityChange(() => queueMicrotask(this.request)),
      this.lifecycle.onSignOut(this.clear),
    ];
  }

  stop(): void {
    this.stopped = true;
    this.stopController.abort();
  }

  private publishWhileRequested(): Promise<void> {
    this.requested = false;
    return this.publishCurrent()
      .catch(warnPublishFailed)
      .then(() => this.publishAgainOrStop());
  }

  private publishAgainOrStop(): Promise<void> | void {
    if (this.requested) return this.publishWhileRequested();
    this.running = false;
  }

  private async publishCurrent(): Promise<void> {
    const track = this.lifecycle.hasSignedInUser() ? this.queue.getState().currentTrack() : null;
    this.writeIfChanged(JSON.stringify(await this.snapshotOf(track)));
    if (track !== null) this.downloadCoverOnce(track.artworkUrl);
  }

  private async snapshotOf(track: PlaybackTrack | null): Promise<object> {
    if (!this.lifecycle.hasSignedInUser()) return SIGNED_OUT;
    if (track === null) return { signedIn: true, nowPlaying: null };
    const player = await playerStatus();
    return {
      signedIn: true,
      nowPlaying: nowPlaying(this.queue, track, player, this.writtenCoverFor(track)),
    };
  }

  private writtenCoverFor({ artworkUrl }: PlaybackTrack): string | null {
    return this.hasWrittenCover(artworkUrl) ? COVER_FILE_NAME : null;
  }

  private hasWrittenCover(artworkUrl: string | null): boolean {
    return this.cover?.artworkUrl === artworkUrl && this.cover.written;
  }

  private downloadCoverOnce(artworkUrl: string | null): void {
    if (artworkUrl === null || !this.needsCover(artworkUrl)) return;
    const attempt: CoverState = { artworkUrl, written: false };
    this.cover = attempt;
    this.coverWrites = this.coverWrites.then(() => this.writeUnlessSuperseded(attempt));
    void this.coverWrites.then(() => this.republishWhenWritten(attempt));
  }

  private needsCover(artworkUrl: string): boolean {
    return !this.stopped && this.cover?.artworkUrl !== artworkUrl;
  }

  private writeUnlessSuperseded(attempt: CoverState): Promise<void> | void {
    if (this.isSuperseded(attempt)) return;
    return writeCover(this.widget, attempt.artworkUrl, this.stopController.signal).then(
      (written) => {
        attempt.written = written;
      },
    );
  }

  private republishWhenWritten(attempt: CoverState): void {
    if (this.isSuperseded(attempt) || !attempt.written) return;
    if (isStillCurrent(this.queue, this.lifecycle, attempt.artworkUrl)) this.request();
  }

  private isSuperseded(attempt: CoverState): boolean {
    return this.stopped || this.cover !== attempt;
  }

  private writeIfChanged(json: string): void {
    if (this.stopped || json === this.lastWrittenJson) return;
    this.widget.writeSnapshot(json);
    this.lastWrittenJson = json;
    this.widget.reloadWidget();
  }
}

function isStillCurrent(
  queue: QueueStoreAccess,
  lifecycle: SessionLifecycle,
  artworkUrl: string,
): boolean {
  return lifecycle.hasSignedInUser() && queue.getState().currentTrack()?.artworkUrl === artworkUrl;
}

function writeCover(
  widget: WidgetBridge,
  artworkUrl: string,
  stopped: AbortSignal,
): Promise<boolean> {
  return withDeadline(widget.writeCoverFromUrl(artworkUrl, COVER_FILE_NAME), COVER_TIMEOUT_MS, {
    onExpire: () => new CoverWriteTimeoutError(),
    signal: stopped,
  }).then(
    () => true,
    (error: unknown) => {
      warnPublishFailed(error);
      return false;
    },
  );
}

function nowPlaying(
  queue: QueueStoreAccess,
  track: PlaybackTrack,
  player: PlayerStatus,
  coverFileName: string | null,
) {
  const { durationSec, ...playing } = player;
  return {
    ...titleAndArtist(track),
    ...queueFields(queue),
    ...playing,
    durationSec: durationSec > 0 ? durationSec : (track.durationSeconds ?? 0),
    coverFileName,
  };
}

function titleAndArtist({ title, artist }: PlaybackTrack) {
  return { title, artist };
}

function queueFields(queue: QueueStoreAccess) {
  const { repeatMode, shuffled, source } = queue.getState();
  return { source: sourceLabel(source), shuffle: shuffled, repeat: repeatMode };
}

function sourceLabel(source: QueueSource | null): string | null {
  if (source === null) return null;
  if (source.kind === 'playlist') return source.name;
  if (source.kind === 'search') return source.query;
  return 'Library';
}

function playerStatus(): Promise<PlayerStatus> {
  return Promise.all([TrackPlayer.getPlaybackState(), TrackPlayer.getProgress()])
    .then(([{ state }, progress]) => playerStatusOf(state, progress))
    .catch(() => IDLE_PLAYER);
}

function playerStatusOf(state: State, { position, duration }: Progress): PlayerStatus {
  return {
    isPlaying: state === State.Playing,
    positionSec: Math.floor(position),
    durationSec: Math.floor(duration),
  };
}

function warnPublishFailed(error: unknown): void {
  const name = error instanceof Error ? error.name : 'non-Error';
  warn(`[widget] snapshot publish failed: ${name}`);
}
