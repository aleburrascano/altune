export const NORMAL_RATE = 1;

const THREE_QUARTERS = 0.75;
const ONE_AND_A_QUARTER = 1.25;
const ONE_AND_A_HALF = 1.5;
const ONE_AND_THREE_QUARTERS = 1.75;
const DOUBLE = 2;

export const PLAYBACK_RATES: readonly number[] = [
  THREE_QUARTERS,
  NORMAL_RATE,
  ONE_AND_A_QUARTER,
  ONE_AND_A_HALF,
  ONE_AND_THREE_QUARTERS,
  DOUBLE,
];

export function isRate(value: number): boolean {
  return PLAYBACK_RATES.includes(value);
}

export function rateLabel(rate: number): string {
  return `${String(rate)}×`;
}
