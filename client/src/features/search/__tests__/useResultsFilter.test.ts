import { act, renderHook } from '@testing-library/react-native';

import { useResultsFilter } from '@features/search/view/useResultsFilter';

interface QueryProps {
  query: string;
}

describe('useResultsFilter resets to "all" only when a new query is committed', () => {
  it('keeps the chosen filter while the query is unchanged and resets it on a new query', () => {
    const { result, rerender } = renderHook(({ query }: QueryProps) => useResultsFilter(query), {
      initialProps: { query: 'radiohead' },
    });

    act(() => result.current.setFilter('track'));
    rerender({ query: 'radiohead' });
    expect(result.current.filter).toBe('track');

    rerender({ query: 'bjork' });
    expect(result.current.filter).toBe('all');
  });
});
