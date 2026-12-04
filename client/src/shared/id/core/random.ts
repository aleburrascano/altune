export type Random = () => number;

const BASE36 = 36;

export function randomBase36(random: Random, length: number): string {
  let text = '';
  for (let i = 0; i < length; i += 1) {
    text += Math.floor(random() * BASE36).toString(BASE36);
  }
  return text;
}
