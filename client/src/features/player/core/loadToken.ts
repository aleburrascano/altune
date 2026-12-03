export interface LoadToken {
  isStale(): boolean;
}

export interface LoadTokens {
  claim(): LoadToken;
  current(): LoadToken;
  invalidate(): void;
}

export function createLoadTokens(): LoadTokens {
  let generation = 0;
  function tokenFor(issued: number): LoadToken {
    return { isStale: () => issued !== generation };
  }
  return {
    claim: () => tokenFor(++generation),
    current: () => tokenFor(generation),
    invalidate: () => {
      generation += 1;
    },
  };
}
