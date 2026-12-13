const MAX_LETTERS = 2;
const WORD_STARTING_WITH_LETTER_OR_DIGIT = /^[\p{L}\p{N}]/u;
const WHITESPACE = /\s+/;

export function initials(name: string): string {
  return name
    .split(WHITESPACE)
    .filter((word) => WORD_STARTING_WITH_LETTER_OR_DIGIT.test(word))
    .slice(0, MAX_LETTERS)
    .map((word) => (word[0] ?? '').toUpperCase())
    .join('');
}
