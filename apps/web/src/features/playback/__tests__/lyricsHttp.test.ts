import { describe, expect, it } from 'vitest';
import { createApiClient } from '@shared/apiClient';
import { ContractError } from '@shared/failure';
import { createHttpLyricsPort } from '@features/playback/adapters/http/playbackHttp';
import { lyricsFactory, syncedLineFactory } from '@testing/factories';
import { jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import type { ScriptedReply } from '@testing/scriptedFetch';

const STATUS_OK = 200;
const BASE = 'https://api.example.com';
const SECOND_LINE_MS = 5000;

function wired(replies: readonly ScriptedReply[]) {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: BASE },
    { fetch: script.fetch, accessToken: () => Promise.resolve('tok') },
  );
  return { script, lyrics: createHttpLyricsPort(client) };
}

describe('the lyrics port', () => {
  it('asks for the lyrics by title and artist and reads the lines, writers and copyright', async () => {
    const { script, lyrics } = wired([
      jsonReply(
        STATUS_OK,
        lyricsFactory.build({
          plain: 'one\ntwo',
          copyright: '(c) Example',
          writers: ['Ada'],
          synced_lines: [
            syncedLineFactory.build({ line: 'one', milliseconds: 1000 }),
            syncedLineFactory.build({ line: 'two', milliseconds: SECOND_LINE_MS }),
          ],
        }),
      ),
    ]);

    const found = await lyrics.get({ title: 'Song & Dance', artist: 'Ada Artist' });

    const url = new URL(script.requests[0]?.url ?? '');
    expect(url.pathname).toBe('/v1/discovery/lyrics');
    expect(Object.fromEntries(url.searchParams)).toEqual({
      kind: 'track',
      title: 'Song & Dance',
      subtitle: 'Ada Artist',
    });
    expect(found).toEqual({
      plain: 'one\ntwo',
      copyright: '(c) Example',
      writers: ['Ada'],
      syncedLines: [
        { line: 'one', milliseconds: 1000 },
        { line: 'two', milliseconds: SECOND_LINE_MS },
      ],
    });
  });

  it('leaves out the artist when there is none', async () => {
    const { script, lyrics } = wired([jsonReply(STATUS_OK, lyricsFactory.build())]);

    await lyrics.get({ title: 'Song', artist: '' });

    expect(new URL(script.requests[0]?.url ?? '').searchParams.has('subtitle')).toBe(false);
  });

  it('reads missing lists as empty', async () => {
    const { lyrics } = wired([
      jsonReply(STATUS_OK, { plain: 'la', copyright: '', synced_lines: null, writers: null }),
    ]);

    const found = await lyrics.get({ title: 'Song', artist: 'Ada' });

    expect(found.syncedLines).toEqual([]);
    expect(found.writers).toEqual([]);
  });

  it('rejects an answer that is not lyrics', async () => {
    const { lyrics } = wired([jsonReply(STATUS_OK, { plain: 5 })]);

    await expect(lyrics.get({ title: 'Song', artist: 'Ada' })).rejects.toBeInstanceOf(
      ContractError,
    );
  });
});
