import { useEffect } from 'react';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { commandForKey, SEEK_STEP_MS } from '@features/playback/core/shortcuts';
import type { KeyTarget, PlayerCommand } from '@features/playback/core/shortcuts';
import type { Player } from '@features/playback/ports/player';

const EDITABLE_TAGS: readonly string[] = ['INPUT', 'TEXTAREA', 'SELECT'];
const CONTROL_TAGS: readonly string[] = ['BUTTON', 'A', 'SUMMARY'];
const BUTTON_LIKE_INPUTS: readonly string[] = ['range', 'checkbox', 'radio', 'button', 'submit'];

function targetKindOf(target: EventTarget | null): KeyTarget {
  if (!(target instanceof HTMLElement)) return 'other';
  if (target.isContentEditable) return 'editable';
  if (target instanceof HTMLInputElement && BUTTON_LIKE_INPUTS.includes(target.type)) {
    return 'control';
  }
  if (EDITABLE_TAGS.includes(target.tagName)) return 'editable';
  return CONTROL_TAGS.includes(target.tagName) ? 'control' : 'other';
}

function isOverAnotherDialog(target: EventTarget | null): boolean {
  const open = document.querySelector('[role="dialog"]');
  if (open === null) return false;
  return !(target instanceof Node && open.contains(target) && isNowPlaying(open));
}

function isNowPlaying(dialog: Element): boolean {
  return dialog.querySelector('.player-now') !== null;
}

function run(command: PlayerCommand, player: Player, openQueue: () => void): void {
  const { positionMs, durationMs } = player.getSnapshot();
  switch (command) {
    case 'toggle':
      player.toggle();
      return;
    case 'next':
      player.skipNext();
      return;
    case 'previous':
      player.skipPrevious();
      return;
    case 'back':
      player.seek(Math.max(0, positionMs - SEEK_STEP_MS));
      return;
    case 'forward':
      player.seek(durationMs > 0 ? Math.min(durationMs, positionMs + SEEK_STEP_MS) : positionMs);
      return;
    case 'shuffle':
      player.toggleShuffle();
      return;
    case 'repeat':
      player.cycleRepeat();
      return;
    case 'queue':
      openQueue();
      return;
  }
}

export function useShortcuts(
  player: Player,
  openQueue: () => void,
  shortcuts: ShortcutsPreference,
): void {
  useEffect(() => {
    if (shortcuts === 'off') return undefined;
    function onKeyDown(event: KeyboardEvent): void {
      if (player.getSnapshot().current === null) return;
      if (isOverAnotherDialog(event.target)) return;
      const command = commandForKey({
        key: event.key,
        ctrlKey: event.ctrlKey,
        metaKey: event.metaKey,
        altKey: event.altKey,
        target: targetKindOf(event.target),
      });
      if (command === null) return;
      event.preventDefault();
      run(command, player, openQueue);
    }
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [player, openQueue, shortcuts]);
}
