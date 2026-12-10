import * as SecureStore from 'expo-secure-store';

type SecureStoreOperation = 'get' | 'set' | 'delete';

export interface SecureStoreDouble {
  reset(): void;
  seed(key: string, value: string): void;
  read(key: string): string | undefined;
  keys(): string[];
  failNext(operation: SecureStoreOperation, error?: Error): void;
  optionsOf(operation: SecureStoreOperation): unknown[];
}

function isSecureStoreDouble(value: unknown): value is SecureStoreDouble {
  return typeof value === 'object' && value !== null && 'seed' in value && 'failNext' in value;
}

function secureStoreDoubleOf(module: unknown): SecureStoreDouble {
  const candidate: unknown = Reflect.get(Object(module), '__secureStore');
  if (isSecureStoreDouble(candidate)) return candidate;
  throw new Error('expo-secure-store is not the jest double');
}

export const secureStoreDouble = secureStoreDoubleOf(SecureStore);
