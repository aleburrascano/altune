import { strings } from '@generated/strings';

export type PlayerCommand =
  | 'toggle'
  | 'next'
  | 'previous'
  | 'back'
  | 'forward'
  | 'shuffle'
  | 'repeat'
  | 'queue';

export type KeyTarget = 'editable' | 'control' | 'other';

export interface KeyPress {
  readonly key: string;
  readonly ctrlKey: boolean;
  readonly metaKey: boolean;
  readonly altKey: boolean;
  readonly target: KeyTarget;
}

export const SEEK_STEP_MS = 10_000;

const LETTER_COMMANDS: ReadonlyMap<string, PlayerCommand> = new Map([
  ['k', 'toggle'],
  ['n', 'next'],
  ['p', 'previous'],
  ['j', 'back'],
  ['l', 'forward'],
  ['s', 'shuffle'],
  ['r', 'repeat'],
  ['q', 'queue'],
]);

const KEY_COMMANDS: ReadonlyMap<string, PlayerCommand> = new Map([
  [' ', 'toggle'],
  ['ArrowLeft', 'back'],
  ['ArrowRight', 'forward'],
]);

export const SHORTCUT_HELP: readonly (readonly [string, string])[] = [
  [strings.playback.shortcuts.playPause.keys.title, strings.playback.shortcuts.playPause.body],
  ['N', strings.playback.transport.nextTrack.action],
  ['P', strings.playback.transport.previousTrack.action],
  [strings.playback.shortcuts.back.keys.title, strings.playback.shortcuts.back.body],
  [strings.playback.shortcuts.forward.keys.title, strings.playback.shortcuts.forward.body],
  ['S', strings.playback.shuffle.action],
  ['R', strings.playback.repeatMode.action],
  ['Q', strings.playback.queue.title],
];

export function commandForKey(press: KeyPress): PlayerCommand | null {
  if (press.ctrlKey || press.metaKey || press.altKey || press.target === 'editable') return null;
  const letter = LETTER_COMMANDS.get(press.key.toLowerCase());
  if (letter !== undefined) return letter;
  return press.target === 'other' ? (KEY_COMMANDS.get(press.key) ?? null) : null;
}
