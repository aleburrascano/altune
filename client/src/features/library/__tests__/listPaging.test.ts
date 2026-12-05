import {
  GROUP_PAGE_SIZE,
  nextGroupPageOffset,
  pagedListControls,
} from '@features/library/core/listPaging';

const DEFAULT_PAGE_SIZE = 50;
const SHORT_PAGE_SIZE = 49;
const CUSTOM_PAGE_SIZE = 5;
const CUSTOM_PAGE_OFFSET = 10;
const CUSTOM_NEXT_OFFSET = 15;

describe('nextGroupPageOffset', () => {
  it('advances past a full default-sized page', () => {
    expect(GROUP_PAGE_SIZE).toBe(DEFAULT_PAGE_SIZE);
    expect(nextGroupPageOffset(DEFAULT_PAGE_SIZE, 0)).toBe(DEFAULT_PAGE_SIZE);
  });

  it('ends the list when a default-sized page comes back short', () => {
    expect(nextGroupPageOffset(SHORT_PAGE_SIZE, 0)).toBeUndefined();
  });

  it('advances past a full page at a custom page size', () => {
    expect(nextGroupPageOffset(CUSTOM_PAGE_SIZE, CUSTOM_PAGE_OFFSET, CUSTOM_PAGE_SIZE)).toBe(
      CUSTOM_NEXT_OFFSET,
    );
  });
});

function build(over: Partial<Parameters<typeof pagedListControls>[0]> = {}) {
  const fetchNextPage = jest.fn();
  const refetch = jest.fn();
  const controls = pagedListControls({
    hasNextPage: true,
    isFetchingNextPage: false,
    isFetchNextPageError: false,
    fetchNextPage,
    refetch,
    ...over,
  });
  return { controls, fetchNextPage, refetch };
}

describe('pagedListControls', () => {
  it('fetches the next page when one exists and nothing is in flight', () => {
    const { controls, fetchNextPage } = build();
    controls.onEndReached();
    expect(fetchNextPage).toHaveBeenCalledTimes(1);
  });

  it.each([{ hasNextPage: false }, { isFetchingNextPage: true }, { isFetchNextPageError: true }])(
    'does not fetch when %o',
    (over) => {
      const { controls, fetchNextPage } = build(over);
      controls.onEndReached();
      expect(fetchNextPage).not.toHaveBeenCalled();
    },
  );

  it('refetch calls through', () => {
    const { controls, refetch } = build();
    controls.refetch();
    expect(refetch).toHaveBeenCalledTimes(1);
  });
});
