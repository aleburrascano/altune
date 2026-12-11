import type { AddOutcome, CreatedPlaylist } from '@features/library/core/types';
import { strings } from '@generated/strings';

export const MAX_NAME_BYTES = 100;

export type NameCheck =
  | { readonly ok: true; readonly name: string }
  | { readonly ok: false; readonly problem: string };

function utf8Length(text: string): number {
  return new TextEncoder().encode(text).length;
}

export function checkName(raw: string, current: string | null): NameCheck {
  const name = raw.trim();
  if (name === '') return { ok: false, problem: strings.library.name.missing.failed };
  if (utf8Length(name) > MAX_NAME_BYTES) {
    return {
      ok: false,
      problem: strings.library.name.tooLong.failed({ limit: MAX_NAME_BYTES }),
    };
  }
  if (name === current) return { ok: false, problem: strings.library.name.same.failed };
  return { ok: true, name };
}

export function addedText(outcome: AddOutcome, playlistName: string): string {
  if (outcome.added === 0) {
    return strings.library.addToPlaylist.alreadyThere.status({
      count: outcome.skipped,
      name: playlistName,
    });
  }
  const added = strings.library.addToPlaylist.added.status({
    count: outcome.added,
    name: playlistName,
  });
  if (outcome.skipped === 0) return added;
  return `${added} ${strings.library.addToPlaylist.skipped.status({ count: outcome.skipped })}`;
}

export function createdText({ playlist, outcome }: CreatedPlaylist): string {
  if (outcome === null) {
    return strings.library.addToPlaylist.notAdded.failed({ name: playlist.name });
  }
  return `${strings.library.addToPlaylist.created.status({ name: playlist.name })} ${addedText(outcome, playlist.name)}`;
}
