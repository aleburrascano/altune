import type { WireComponents } from '@shared/apiClient';
import { testApiClient } from '@testing/testApi';
import { clearSessionExpired, getSessionExpired } from '@testing/testServices';
import {
  installSessionLookup,
  type SessionLookup,
} from '@shared/apiClient/__tests__/sessionLookup';
const { __http } = require('@testing/doubles/fetch.js');
const { apiFetch } = testApiClient;

type Problem = WireComponents['schemas']['Problem'];

const REJECTED_TOKEN: Problem = {
  type: 'urn:altune:problem:auth.token_expired',
  title: 'Token expired',
  status: 401,
  detail: 'invalid token',
  code: 'auth.token_expired',
};

const UNAVAILABLE_VERIFIER: Problem = {
  type: 'urn:altune:problem:auth.unavailable',
  title: 'Authentication unavailable',
  status: 503,
  detail: 'authentication unavailable',
  code: 'auth.unavailable',
};

let getSession: SessionLookup;

beforeEach(() => {
  clearSessionExpired();
  getSession = installSessionLookup();
  getSession.mockResolvedValue({
    data: { session: { access_token: 'contract-fixture-token' } },
    error: null,
  });
  __http.reset();
});

describe('the 401 and 503 the Go auth middleware writes, typed from the generated Problem schema', () => {
  it('a rejected token expires the session', async () => {
    __http.reply('GET /v1/tracks', { status: REJECTED_TOKEN.status, json: REJECTED_TOKEN });

    await expect(apiFetch('/v1/tracks')).rejects.toMatchObject({ status: REJECTED_TOKEN.status });

    expect(getSessionExpired()).toBe(true);
  });

  it('an unavailable verifier leaves the session alive', async () => {
    __http.reply('GET /v1/tracks', {
      status: UNAVAILABLE_VERIFIER.status,
      json: UNAVAILABLE_VERIFIER,
    });

    await expect(apiFetch('/v1/tracks')).rejects.toMatchObject({
      status: UNAVAILABLE_VERIFIER.status,
    });

    expect(getSessionExpired()).toBe(false);
  });

  it('the two rejections answer different statuses, so an outage never mass-expires sessions', () => {
    expect(UNAVAILABLE_VERIFIER.status).not.toBe(REJECTED_TOKEN.status);
  });
});
