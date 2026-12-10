export type Override<T, K extends keyof T, V> = Omit<T, K> & {
  readonly [P in keyof Pick<T, K>]: V;
};

export type Present<T, K extends keyof T> = Omit<T, K> & Required<Pick<T, K>>;

export type Optional<T, K extends keyof T> = Omit<T, K> & {
  readonly [P in K]?: T[P] | undefined;
};

export type Loose<T> = { readonly [P in keyof T]?: T[P] | undefined };
