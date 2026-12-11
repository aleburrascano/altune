import { errorBodyFactory, tokenBodyFactory } from '@testing/factories';
import { memoryStorage } from '@testing/memoryStorage';
import { jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { mount } from '@/web';

const ORIGIN = 'https://altune.test';
const STATUS_OK = 200;
const STATUS_BAD_REQUEST = 400;

function containerInDocument(): HTMLElement {
  const container = document.createElement('div');
  document.body.append(container);
  return container;
}

describe('mount', () => {
  afterEach(() => {
    document.body.replaceChildren();
  });

  it('draws the sign-in screen when the cookie is refused, asking the page origin', async () => {
    const wire = scriptedFetch([
      jsonReply(
        STATUS_BAD_REQUEST,
        errorBodyFactory.build({ code: STATUS_BAD_REQUEST, error_code: 'refresh_token_not_found' }),
      ),
    ]);

    mount(containerInDocument(), ORIGIN, { storage: memoryStorage(), fetch: wire.fetch });

    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    expect(wire.requests[0]?.url).toBe(`${ORIGIN}/auth/v1/token?grant_type=refresh_token`);
  });

  it('draws the shell when the cookie restores a session', async () => {
    const wire = scriptedFetch([jsonReply(STATUS_OK, tokenBodyFactory.build())]);

    mount(containerInDocument(), ORIGIN, { storage: memoryStorage(), fetch: wire.fetch });

    expect(await screen.findByRole('heading', { name: 'Discover' })).toBeInTheDocument();
  });
});
