import type { KeyTarget, PlayerCommand } from '@features/playback/core/shortcuts';
import { commandForKey, SEEK_STEP_MS } from '@features/playback/core/shortcuts';
import type { Player } from '@features/playback/ports/player';
import { usePerformAction } from '@shared/actions';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import type { ActionName } from '@shared/telemetry';
import { useEffect } from 'react';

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

const ACTION_OF_COMMAND: Readonly<Record<PlayerCommand, ActionName>> = {
  toggle: 'player-ui.transport.toggle',
  next: 'player-ui.transport.next',
  previous: 'player-ui.transport.previous',
  back: 'player-ui.seek.back',
  forward: 'player-ui.seek.forward',
  shuffle: 'player-ui.shuffle.toggle',
  repeat: 'player-ui.repeat.cycle',
  queue: 'player-ui.queue.open',
};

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
  const perform = usePerformAction();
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
      perform(ACTION_OF_COMMAND[command]);
      run(command, player, openQueue);
    }
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [player, openQueue, shortcuts, perform]);
}
