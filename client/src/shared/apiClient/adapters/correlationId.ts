import type { Random } from '@shared/id';

export const CORRELATION_HEADER = 'X-Correlation-ID';

const ID_BYTES = 8;
const BYTE_VALUES = 256;

export function newCorrelationId(random: Random): string {
  let id = '';
  for (let i = 0; i < ID_BYTES; i += 1) {
    id += Math.floor(random() * BYTE_VALUES)
      .toString(16)
      .padStart(2, '0');
  }
  return id;
}
