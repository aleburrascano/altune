import type { Random } from '@shared/id';

export const CORRELATION_HEADER = 'X-Correlation-ID';

const ID_BYTES = 8;
const BYTE_VALUES = 256;
const HEX_RADIX = 16;
const HEX_BYTE_WIDTH = 2;

export function newCorrelationId(random: Random): string {
  let id = '';
  for (let i = 0; i < ID_BYTES; i += 1) {
    id += Math.floor(random() * BYTE_VALUES)
      .toString(HEX_RADIX)
      .padStart(HEX_BYTE_WIDTH, '0');
  }
  return id;
}
