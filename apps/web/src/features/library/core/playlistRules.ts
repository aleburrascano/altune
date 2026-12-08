import type { AddOutcome, CreatedPlaylist } from '@features/library/core/types';

export const MAX_NAME_LENGTH = 100;

export type NameCheck =
  | { readonly ok: true; readonly name: string }
  | { readonly ok: false; readonly problem: string };

export function checkName(raw: string, current: string | null): NameCheck {
  const name = raw.trim();
  if (name === '') return { ok: false, problem: 'Give the playlist a name.' };
  if (name.length > MAX_NAME_LENGTH) {
    return { ok: false, problem: `Use ${String(MAX_NAME_LENGTH)} characters or fewer.` };
  }
  if (name === current) return { ok: false, problem: 'That is already its name.' };
  return { ok: true, name };
}

export function addedText(outcome: AddOutcome, playlistName: string): string {
  if (outcome.added === 0) {
    return outcome.skipped === 1
      ? `Already in ${playlistName}.`
      : `All ${String(outcome.skipped)} tracks were already in ${playlistName}.`;
  }
  const added = outcome.added === 1 ? 'Added to' : `Added ${String(outcome.added)} tracks to`;
  const skipped = outcome.skipped === 0 ? '' : ` ${String(outcome.skipped)} already there.`;
  return `${added} ${playlistName}.${skipped}`;
}

export function createdText({ playlist, outcome }: CreatedPlaylist): string {
  if (outcome === null) {
    return `Created ${playlist.name}, but the tracks could not be added. Add them from the playlist.`;
  }
  return `Created ${playlist.name}. ${addedText(outcome, playlist.name)}`;
}
