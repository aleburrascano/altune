import type { RepeatMode } from '@features/playback/core/queue';
import type { PlayerSnapshot, PlayFailure } from '@features/playback/ports/player';
import { strings } from '@generated/strings';
import type { IconName } from '@shared/icons';
import { failureReason } from '@shared/ui';

const MS_PER_SECOND = 1000;

const REPEAT_LABELS: Readonly<Record<RepeatMode, string>> = {
  off: strings.playback.repeatMode.off.action,
  all: strings.playback.repeatMode.all.action,
  one: strings.playback.repeatMode.one.action,
};

export function repeatLabel(mode: RepeatMode): string {
  return REPEAT_LABELS[mode];
}

export function failureMessage(failure: PlayFailure): string {
  if (failure === 'unplayable') return strings.playback.play.unplayable.failed;
  return strings.playback.play.failed({ reason: failureReason(failure) });
}

function isActive(snapshot: PlayerSnapshot): boolean {
  return snapshot.phase === 'playing' || snapshot.phase === 'loading';
}

export function playButtonLabel(snapshot: PlayerSnapshot): string {
  return isActive(snapshot)
    ? strings.playback.transport.pause.action
    : strings.playback.transport.play.action;
}

export function playButtonIcon(snapshot: PlayerSnapshot): IconName {
  return isActive(snapshot) ? 'pause' : 'play';
}

export function seconds(ms: number): number {
  return Math.floor(ms / MS_PER_SECOND);
}

export function canMoveUp(snapshot: PlayerSnapshot, index: number): boolean {
  return index > snapshot.currentIndex + 1;
}

export function canMoveDown(snapshot: PlayerSnapshot, index: number): boolean {
  return index > snapshot.currentIndex && index < snapshot.queue.length - 1;
}
