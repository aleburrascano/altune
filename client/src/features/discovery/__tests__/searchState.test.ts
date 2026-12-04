import { onSignOut, runSignOutCleanups } from '@testing/testServices';
import { createSearchStateStore } from '@features/discovery/core/searchStateStore';

function neverSignsOut(): () => void {
  return () => undefined;
}

describe('searchState preserves the last query across a detail round trip', () => {
  it('reads back exactly what was written', () => {
    const searchState = createSearchStateStore(neverSignsOut);
    searchState.set('radiohead', 'radioh');

    expect(searchState.get()).toEqual({ query: 'radiohead', inputValue: 'radioh' });
  });

  it('reflects the most recent write, not a stale snapshot', () => {
    const searchState = createSearchStateStore(neverSignsOut);
    searchState.set('first', 'fir');
    searchState.set('second', 'sec');

    expect(searchState.get()).toEqual({ query: 'second', inputValue: 'sec' });
  });

  it('keeps the committed query and the input value as independent fields', () => {
    const searchState = createSearchStateStore(neverSignsOut);
    searchState.set('committed value', 'typed value');

    const state = searchState.get();

    expect(state.query).toBe('committed value');
    expect(state.inputValue).toBe('typed value');
  });

  it('resetSearchState returns both fields to empty strings', () => {
    const searchState = createSearchStateStore(neverSignsOut);
    searchState.set('committed value', 'typed value');

    searchState.reset();

    expect(searchState.get()).toEqual({ query: '', inputValue: '' });
  });

  it('defaults both fields to empty strings before anything has been written', () => {
    const searchState = createSearchStateStore(neverSignsOut);

    expect(searchState.get()).toEqual({ query: '', inputValue: '' });
  });

  it('keeps each store independent of the others', () => {
    const first = createSearchStateStore(neverSignsOut);
    const second = createSearchStateStore(neverSignsOut);

    first.set('radiohead', 'radiohead');

    expect(second.get()).toEqual({ query: '', inputValue: '' });
  });
});

describe('searchState registration with the sign-out registry', () => {
  it('is reset when the sign-out cleanups run once registered', () => {
    const searchState = createSearchStateStore(onSignOut);
    searchState.set('radiohead', 'radiohead');

    runSignOutCleanups();

    expect(searchState.get()).toEqual({ query: '', inputValue: '' });
  });

  it('survives the sign-out cleanups while nothing registered it', () => {
    const searchState = createSearchStateStore(neverSignsOut);
    searchState.set('radiohead', 'radiohead');

    runSignOutCleanups();

    expect(searchState.get()).toEqual({ query: 'radiohead', inputValue: 'radiohead' });
  });
});
