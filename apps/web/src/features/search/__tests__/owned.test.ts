import {
  anyAcquiring,
  collapsedText,
  libraryCountText,
  playableOf,
  playableTracks,
  saveActionable,
  saveLabel,
  saveStateOf,
  saveText,
} from '@features/search/core/owned';
import { strings } from '@generated/strings';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const OWNED = { ownedTrackId: 'lib-1' };
const TWO = 2;
const TWELVE = 12;

describe('ownership of a result', () => {
  it.each([
    [null, 'add'],
    ['pending', 'saving'],
    ['ready', 'ready'],
    ['failed', 'failed'],
    ['unknown', 'unknown'],
  ] as const)('reads server status %s as the save state %s', (status, state) => {
    expect(saveStateOf(hitOf({ ...OWNED, ownedStatus: status }))).toBe(state);
  });

  it('lets only an unsaved or failed track be pressed', () => {
    expect(saveActionable('add')).toBe(true);
    expect(saveActionable('failed')).toBe(true);
    expect(saveActionable('saving')).toBe(false);
    expect(saveActionable('ready')).toBe(false);
    expect(saveActionable('unknown')).toBe(false);
  });

  it('words each state for the button and for a screen reader', () => {
    expect(saveText('add')).toBe('Save');
    expect(saveText('unknown')).toBe('In library');
    expect(saveLabel('failed', 'First Light')).toBe('Retry saving First Light');
    expect(saveLabel('saving', 'First Light')).toBe('First Light is downloading');
  });

  it.each([
    ['add', strings.search.save.add.action, strings.search.save.add.label({ title: 'T' })],
    ['saving', strings.search.save.saving.status, strings.search.save.saving.label({ title: 'T' })],
    ['ready', strings.search.save.saved.status, strings.search.save.saved.label({ title: 'T' })],
    ['failed', strings.search.save.retry.action, strings.search.save.retry.label({ title: 'T' })],
    [
      'unknown',
      strings.library.track.ready.status,
      strings.search.save.saved.label({ title: 'T' }),
    ],
  ] as const)('words the %s state on the button and for a screen reader', (state, text, label) => {
    expect(saveText(state)).toBe(text);
    expect(saveLabel(state, 'T')).toBe(label);
  });

  it('cannot play a ready track the server gave no library id', () => {
    expect(playableOf(hitOf({ ownedStatus: 'ready', ownedTrackId: null }))).toBeNull();
  });

  it('says how many other artists share the name, and nothing when none do', () => {
    expect(collapsedText(hitOf({ collapsedArtists: TWO }))).toBe(
      strings.search.collapsed.count.body({ count: TWO }),
    );
    expect(collapsedText(hitOf())).toBeNull();
  });

  it('shows the plain count when the track total is unknown or zero', () => {
    const plain = strings.search.owned.count.body({ count: TWO });

    expect(libraryCountText(hitOf({ kind: 'album', ownedCount: TWO, trackCount: 0 }))).toBe(plain);
    expect(libraryCountText(hitOf({ kind: 'album', ownedCount: TWO, trackCount: null }))).toBe(
      plain,
    );
  });

  it('plays only what the server says is ready in the library', () => {
    const ready = hitOf({ ...OWNED, ownedStatus: 'ready' });
    const pending = hitOf({ ...OWNED, ownedStatus: 'pending' });

    expect(playableOf(ready)).toEqual({
      trackId: 'lib-1',
      title: 'First Light',
      artist: 'Ada Artist',
      artworkUrl: null,
      durationSeconds: null,
    });
    expect(playableOf(pending)).toBeNull();
    expect(playableOf(hitOf())).toBeNull();
    expect(playableTracks([ready, pending, hitOf()])).toHaveLength(1);
  });

  it('knows when something is still downloading', () => {
    expect(anyAcquiring([hitOf(), hitOf({ ...OWNED, ownedStatus: 'pending' })])).toBe(true);
    expect(anyAcquiring([hitOf({ ...OWNED, ownedStatus: 'ready' })])).toBe(false);
  });

  it('shows the server count for an album or artist, never for a track', () => {
    expect(libraryCountText(hitOf({ kind: 'album', ownedCount: TWO, trackCount: TWELVE }))).toBe(
      '2 of 12 in your library',
    );
    expect(libraryCountText(hitOf({ kind: 'artist', ownedCount: TWO }))).toBe('2 in your library');
    expect(libraryCountText(hitOf({ kind: 'album', ownedCount: 0 }))).toBeNull();
    expect(libraryCountText(hitOf({ kind: 'album', ownedCount: null }))).toBeNull();
    expect(libraryCountText(hitOf({ kind: 'track', ownedCount: TWO }))).toBeNull();
  });
});
