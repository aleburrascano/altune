import { QueryClient, useQueryClient } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { useAppMutation } from '@shared/query';
import { httpSearchHistoryPort } from '@features/searchHistory';
import { makeWrapper } from '@testing/makeWrapper';
import { signInTestUser } from '@testing/signInTestUser';
import { discoveryClearHistory } from '@/mobile/bridges/discoveryToSearchHistory';

const { __http } = require('@testing/doubles/fetch.js');

const CLEAR_HISTORY = 'DELETE /v1/discovery/search-history';
const NO_CONTENT = 204;

beforeEach(async () => {
  await signInTestUser();
  __http.reply(CLEAR_HISTORY, { status: NO_CONTENT });
});

describe('the discovery bridge to search history', () => {
  it('clears the history on the server', async () => {
    const wrapper = makeWrapper(new QueryClient());
    const { result } = renderHook(
      () =>
        useAppMutation(
          discoveryClearHistory(useQueryClient(), httpSearchHistoryPort)({ retry: () => false }),
        ),
      { wrapper },
    );

    act(() => result.current.mutate());

    await waitFor(() => expect(__http.countFor(CLEAR_HISTORY)).toBe(1));
  });
});
