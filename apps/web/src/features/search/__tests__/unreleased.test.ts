import type { AcquisitionStatus } from '@features/search/core/hit';
import {
  detailLine,
  hasManyVersions,
  isSaveCardState,
  pendingPollInterval,
  pollBudgetSpent,
  unreleasedAsHit,
  unreleasedCardState,
  versionLine,
} from '@features/search/core/unreleased';
import { strings } from '@generated/strings';
import type { Fields } from '@shared/apiClient';
import { fieldsOf, numberOf, oneOf, textOf, textOrNull } from '@shared/apiClient';
import { hitOf, unreleasedHitOf, versionOf } from '@testing/searchFakes';
import { loadCases, namedRows } from '@testing/testCases';
import { describe, expect, it } from 'vitest';

const OWNED: readonly AcquisitionStatus[] = ['pending', 'ready', 'failed', 'unknown'];

const PENDING = { items: [], pending: true };
const DONE = { items: [], pending: false };
const POLL_MS = 10_000;
const LAST_POLL = 18;
const OVER_BUDGET = 19;
const SECONDS = 215;

describe('asking again for a pending unreleased list', () => {
  it('polls every ten seconds while pending, for three minutes', () => {
    expect(pendingPollInterval(PENDING, 1)).toBe(POLL_MS);
    expect(pendingPollInterval(PENDING, LAST_POLL)).toBe(POLL_MS);
    expect(pendingPollInterval(PENDING, OVER_BUDGET)).toBe(false);
    expect(pendingPollInterval(DONE, 1)).toBe(false);
    expect(pendingPollInterval(undefined, 0)).toBe(false);
  });

  it('calls the budget spent only when it is still pending after the last poll', () => {
    expect(pollBudgetSpent(PENDING, OVER_BUDGET)).toBe(true);
    expect(pollBudgetSpent(PENDING, LAST_POLL)).toBe(false);
    expect(pollBudgetSpent(PENDING, 1)).toBe(false);
    expect(pollBudgetSpent(DONE, OVER_BUDGET)).toBe(false);
    expect(pollBudgetSpent(undefined, OVER_BUDGET)).toBe(false);
  });
});

describe('an unreleased track', () => {
  it('groups its versions only when it has two or more', () => {
    expect(hasManyVersions(unreleasedHitOf({ versions: [versionOf()] }))).toBe(false);
    expect(hasManyVersions(unreleasedHitOf({ versions: [versionOf(), versionOf()] }))).toBe(true);
  });

  it('offers a save action for the states that save, and no other', () => {
    expect(isSaveCardState('add')).toBe(true);
    expect(isSaveCardState('saving')).toBe(true);
    expect(isSaveCardState('failed')).toBe(true);
    expect(isSaveCardState('unknown')).toBe(true);
    expect(isSaveCardState('play')).toBe(false);
    expect(isSaveCardState('open')).toBe(false);
    expect(isSaveCardState('genius')).toBe(false);
    expect(isSaveCardState('disabled')).toBe(false);
  });

  it('is saved as a plain track under the artist in UNRELEASED, with nothing else claimed', () => {
    const link = { provider: 'youtube', externalId: 'y1' };
    const track = unreleasedHitOf({
      title: 'Lost Demo',
      identityKey: 'u-1',
      audioLinks: [link],
      ownedTrackId: 'lib-1',
      ownedStatus: 'pending',
    });

    expect(unreleasedAsHit(track, 'Ada Artist')).toEqual(
      hitOf({
        title: 'Lost Demo',
        subtitle: 'Ada Artist',
        identityKey: 'u-1',
        favoriteKey: '',
        sources: [link],
        album: 'UNRELEASED',
        ownedTrackId: 'lib-1',
        ownedStatus: 'pending',
        confidence: 'medium',
      }),
    );
  });

  it('plays a track the server calls ready even with no library id when it can be saved', () => {
    const track = unreleasedHitOf({
      audioLinks: [{ provider: 'youtube', externalId: 'y1' }],
      ownedStatus: 'ready',
    });

    expect(unreleasedCardState(track, 'Ada Artist')).toBe('play');
  });

  it('opens its link, not play, when it is ready with no library id and no audio', () => {
    const track = unreleasedHitOf({ ownedStatus: 'ready', openUrl: 'https://host.example/u' });

    expect(unreleasedCardState(track, 'Ada Artist')).toBe('open');
  });
});

describe('the lines under an unreleased track', () => {
  it('shows a version length and date, either alone, or nothing', () => {
    expect(versionLine(versionOf({ durationSeconds: SECONDS, releaseDate: '2026-01-02' }))).toBe(
      '3:35 · 2026-01-02',
    );
    expect(versionLine(versionOf({ releaseDate: '2026-01-02' }))).toBe('2026-01-02');
    expect(versionLine(versionOf({ durationSeconds: SECONDS, releaseDate: '' }))).toBe('3:35');
    expect(versionLine(versionOf())).toBeNull();
  });

  it('joins the artist, date, quality and off-streaming mark, skipping the empty ones', () => {
    const full = unreleasedHitOf({
      artistName: 'Ada',
      releaseDate: '2026',
      quality: 'high',
      offStreaming: true,
    });

    expect(detailLine(full)).toBe(
      `Ada · 2026 · high · ${strings.search.unreleased.offStreaming.status}`,
    );
    expect(
      detailLine(unreleasedHitOf({ artistName: 'Ada', releaseDate: '', quality: 'low' })),
    ).toBe('Ada · low');
    expect(detailLine(unreleasedHitOf())).toBe('');
  });
});

const CARD_CASES = loadCases('search', 'unreleased-card.json');

function textOrNullIn(fields: Fields, key: string): string | null {
  return textOrNull(fields[key], key);
}

function cardTrack(spec: Fields) {
  const links = Array.from({ length: numberOf(spec.audioLinks, 'audioLinks') }, (_, index) => ({
    provider: 'youtube',
    externalId: `v${String(index)}`,
  }));
  const status = textOrNullIn(spec, 'ownedStatus');
  return unreleasedHitOf({
    audioLinks: links,
    openUrl: textOrNullIn(spec, 'openUrl'),
    geniusUrl: textOrNullIn(spec, 'geniusUrl'),
    ownedTrackId: textOrNullIn(spec, 'ownedTrackId'),
    ownedStatus: status === null ? null : oneOf(status, OWNED, 'unknown'),
  });
}

describe('the unreleased card: the cases shared with the Swift app', () => {
  it.each(namedRows(CARD_CASES, 'state'))('%s', (_name, row) => {
    const track = cardTrack(fieldsOf(row.track, 'track'));

    expect(unreleasedCardState(track, textOrNullIn(row, 'artistName'))).toBe(
      textOf(row.expect, 'expect'),
    );
  });

  it.each(namedRows(CARD_CASES, 'asResult'))('%s', (_name, row) => {
    const spec = fieldsOf(row.track, 'track');
    const track = unreleasedHitOf({
      title: textOf(spec.title, 'title'),
      bestVersionTitle: textOrNullIn(spec, 'bestVersionTitle'),
      identityKey: textOf(spec.identityKey, 'identityKey'),
      coverUrl: textOrNullIn(spec, 'coverUrl'),
    });
    const expected = fieldsOf(row.expect, 'expect');

    const saved = unreleasedAsHit(track, textOrNullIn(row, 'artistName'));

    expect(saved).toMatchObject({
      kind: textOf(expected.kind, 'kind'),
      title: textOf(expected.title, 'title'),
      subtitle: textOrNullIn(expected, 'subtitle'),
      album: textOf(expected.album, 'album'),
      identityKey: textOf(expected.identityKey, 'identityKey'),
      imageUrl: textOrNullIn(expected, 'imageUrl'),
      confidence: textOf(expected.confidence, 'confidence'),
    });
  });
});
