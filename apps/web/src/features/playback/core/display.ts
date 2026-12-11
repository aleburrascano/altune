import type { RepeatMode } from '@features/playback/core/queue';
import type { PlayerSnapshot, PlayFailure } from '@features/playback/ports/player';
import type { IconName } from '@shared/icons';
import { failureText } from '@shared/ui';

const MS_PER_SECOND = 1000;

const REPEAT_LABELS: Readonly<Record<RepeatMode, string>> = {
  off: 'Repeat: off',
  all: 'Repeat: all tracks',
  one: 'Repeat: this track',
};

export function repeatLabel(mode: RepeatMode): string {
  return REPEAT_LABELS[mode];
}

export function failureMessage(failure: PlayFailure): string {
  if (failure === 'unplayable') return "This track can't be played in this browser.";
  return failureText('play this track', failure);
}

function isActive(snapshot: PlayerSnapshot): boolean {
  return snapshot.phase === 'playing' || snapshot.phase === 'loading';
}

export function playButtonLabel(snapshot: PlayerSnapshot): string {
  return isActive(snapshot) ? 'Pause' : 'Play';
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
