import * as Crypto from 'expo-crypto';

export interface CryptoDouble {
  nextUuid(id: string): void;
  reset(): void;
}

function isCryptoDouble(value: unknown): value is CryptoDouble {
  return typeof value === 'object' && value !== null && 'nextUuid' in value && 'reset' in value;
}

function cryptoDoubleOf(module: unknown): CryptoDouble {
  const candidate: unknown = Reflect.get(Object(module), '__crypto');
  if (isCryptoDouble(candidate)) return candidate;
  throw new Error('expo-crypto is not the jest double');
}

export const cryptoDouble = cryptoDoubleOf(Crypto);
