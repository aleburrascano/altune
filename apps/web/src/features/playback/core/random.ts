const INCREMENT = 0x6d2b79f5;
const FIRST_SHIFT = 15;
const SECOND_SHIFT = 7;
const THIRD_SHIFT = 14;
const SECOND_OR = 61;
const UINT32_RANGE = 4294967296;

function seededDraws(seed: number): () => number {
  let state = seed >>> 0;
  return () => {
    state = (state + INCREMENT) >>> 0;
    const first = Math.imul(state ^ (state >>> FIRST_SHIFT), state | 1);
    const second = (first + Math.imul(first ^ (first >>> SECOND_SHIFT), first | SECOND_OR)) ^ first;
    return (second ^ (second >>> THIRD_SHIFT)) >>> 0;
  };
}

export function shuffledKeys(keys: readonly string[], seed: number): string[] {
  const draw = seededDraws(seed);
  const shuffled = [...keys];
  for (let at = shuffled.length - 1; at > 0; at -= 1) {
    const other = Math.floor((draw() * (at + 1)) / UINT32_RANGE);
    const atKey = shuffled[at];
    const otherKey = shuffled[other];
    if (atKey === undefined || otherKey === undefined) continue;
    shuffled[at] = otherKey;
    shuffled[other] = atKey;
  }
  return shuffled;
}
