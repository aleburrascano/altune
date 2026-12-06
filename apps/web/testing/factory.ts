export interface FactoryOf<T> {
  build(overrides?: Partial<T>): T;
  buildList(count: number, overrides?: Partial<T>): T[];
}

export const Factory = {
  define<T>(make: () => T): FactoryOf<T> {
    function build(overrides?: Partial<T>): T {
      return { ...make(), ...overrides };
    }
    return {
      build,
      buildList: (count, overrides) => Array.from({ length: count }, () => build(overrides)),
    };
  },
};
