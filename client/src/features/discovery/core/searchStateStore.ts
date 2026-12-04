export interface SearchState {
  query: string;
  inputValue: string;
}

export interface SearchStateStore {
  get(): SearchState;
  set(query: string, inputValue: string): void;
  reset(): void;
}

type OnSignOut = (listener: () => void) => () => void;

export function createSearchStateStore(onSignOut: OnSignOut): SearchStateStore {
  let state: SearchState = { query: '', inputValue: '' };

  function reset(): void {
    state = { query: '', inputValue: '' };
  }

  onSignOut(reset);

  return {
    get: () => ({ ...state }),
    set: (query, inputValue) => {
      state = { query, inputValue };
    },
    reset,
  };
}
