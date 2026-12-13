import { createHttpSettingsPort } from '@features/settings/adapters/http/settingsHttp';
import { createApiClient } from '@shared/apiClient';
import { ApiError, ContractError, NetworkFailure } from '@shared/failure';
import { backfillFeaturedResponseFactory } from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { emptyReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const STATUS_TOO_MANY = 429;
const STATUS_CONFLICT = 409;
const NEXT_OFFSET = 500;

function wired(replies: readonly ScriptedReply[]) {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: 'https://api.example.com' },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve('tok'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return { script, port: createHttpSettingsPort(client) };
}

describe('the settings port over HTTP', () => {
  it('posts the first backfill page without an offset and reads the page', async () => {
    const body = backfillFeaturedResponseFactory.build({
      scanned: 500,
      updated: 12,
      failed: 3,
      truncated: true,
      next_offset: NEXT_OFFSET,
    });
    const { script, port } = wired([jsonReply(STATUS_OK, body)]);

    const page = await port.backfillFeatured(0);

    expect(page).toEqual({
      scanned: 500,
      updated: 12,
      failed: 3,
      truncated: true,
      nextOffset: NEXT_OFFSET,
    });
    expect(script.requests[0]?.method).toBe('POST');
    expect(script.requests[0]?.url).toBe('https://api.example.com/v1/tracks/featured-backfill');
  });

  it('asks for the next page with the offset the server gave', async () => {
    const { script, port } = wired([jsonReply(STATUS_OK, backfillFeaturedResponseFactory.build())]);

    await port.backfillFeatured(NEXT_OFFSET);

    expect(script.requests[0]?.url).toBe(
      'https://api.example.com/v1/tracks/featured-backfill?offset=500',
    );
  });

  it('refuses a reply that is not the documented shape', async () => {
    const { port } = wired([jsonReply(STATUS_OK, { scanned: 'many' })]);

    await expect(port.backfillFeatured(0)).rejects.toBeInstanceOf(ContractError);
  });

  it('passes a refusal on as a typed failure', async () => {
    const { port } = wired([
      jsonReply(STATUS_CONFLICT, { code: 'library.backfill_in_progress', title: 'busy' }),
      jsonReply(STATUS_TOO_MANY, { code: 'library.backfill_cooling_down', title: 'wait' }),
    ]);

    await expect(port.backfillFeatured(0)).rejects.toBeInstanceOf(ApiError);
    await expect(port.backfillFeatured(0)).rejects.toMatchObject({ status: STATUS_TOO_MANY });
  });

  it('passes a network failure on as a typed failure', async () => {
    const { port } = wired([new TypeError('Failed to fetch')]);

    await expect(port.backfillFeatured(0)).rejects.toBeInstanceOf(NetworkFailure);
  });

  it('deletes the search history on the server', async () => {
    const { script, port } = wired([emptyReply()]);

    await port.clearSearchHistory();

    expect(script.requests[0]?.method).toBe('DELETE');
    expect(script.requests[0]?.url).toBe('https://api.example.com/v1/discovery/search-history');
  });
});
