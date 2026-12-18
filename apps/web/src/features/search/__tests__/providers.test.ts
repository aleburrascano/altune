import type { ContentFailure } from '@features/search/core/providers';
import { failureText, providerName, providerNote } from '@features/search/core/providers';
import type { ProviderStatus } from '@features/search/core/resultPage';
import { strings } from '@generated/strings';
import { describe, expect, it } from 'vitest';

const NAMED = strings.search.provider.musicbrainz.title;

describe('a provider name', () => {
  it('names a provider the client knows', () => {
    expect(providerName('musicbrainz')).toBe(NAMED);
    expect(providerName('ytmusic')).toBe(strings.search.provider.ytmusic.title);
  });

  it('shows the server key of a provider it does not know', () => {
    expect(providerName('newsource')).toBe('newsource');
  });
});

describe('the note for a source that did not answer well', () => {
  it('says nothing for a source that answered', () => {
    expect(providerNote({ provider: 'deezer', status: 'ok' })).toBeNull();
  });

  it.each<[ProviderStatus, string]>([
    ['timeout', strings.search.provider.timeout.failed({ provider: NAMED })],
    ['error', strings.search.provider.error.failed({ provider: NAMED })],
    ['rate_limited', strings.search.provider.rateLimited.failed({ provider: NAMED })],
    ['circuit_open', strings.search.provider.circuitOpen.failed({ provider: NAMED })],
    ['pending', strings.search.provider.pending.status({ provider: NAMED })],
    ['unknown', strings.search.provider.unknown.failed({ provider: NAMED })],
  ])('words a %s status with the provider named', (status, note) => {
    expect(providerNote({ provider: 'musicbrainz', status })).toBe(note);
  });

  it('gives each status its own words', () => {
    const statuses: readonly ProviderStatus[] = [
      'timeout',
      'error',
      'rate_limited',
      'circuit_open',
      'pending',
      'unknown',
    ];

    const notes = statuses.map((status) => providerNote({ provider: 'deezer', status }));

    expect(new Set(notes).size).toBe(statuses.length);
  });
});

describe('why a list served nothing', () => {
  it.each<[ContentFailure, string]>([
    ['unserved', strings.search.list.unserved.empty],
    ['timeout', strings.search.list.timeout.failed],
    ['rate_limited', strings.search.list.rateLimited.failed],
    ['circuit_open', strings.search.list.circuitOpen.failed],
  ])('says why for %s', (failure, text) => {
    expect(failureText(failure)).toBe(text);
  });

  it('says nothing of its own for a plain error, an unknown code or no code', () => {
    expect(failureText('error')).toBeNull();
    expect(failureText('unknown')).toBeNull();
    expect(failureText(null)).toBeNull();
  });
});
