export type PlaybackPhase = 'loading' | 'playing' | 'paused' | 'ended';

export interface TrackChanged {
  readonly kind: 'trackChanged';
  readonly lastIndex: number | undefined;
  readonly lastPositionSeconds: number | undefined;
  readonly lastTrackDurationSeconds: number | undefined;
}

export interface QueueEnded {
  readonly kind: 'queueEnded';
  readonly index: number;
  readonly positionSeconds: number | undefined;
}

export type PlaybackTransition = TrackChanged | QueueEnded;
