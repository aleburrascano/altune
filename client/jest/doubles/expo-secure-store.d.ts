export const __secureStore: {
  read(key: string): string | undefined;
  failNext(operation: string, error?: Error): void;
  optionsOf(operation: 'get' | 'set' | 'delete'): unknown[];
};
