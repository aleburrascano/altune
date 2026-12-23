export interface ServerFrame {
  readonly id: string;
  readonly event: string;
  readonly data: Readonly<Record<string, unknown>>;
}

export type ParsedBlock =
  | { readonly kind: 'frame'; readonly frame: ServerFrame }
  | {
      readonly kind: 'malformed';
      readonly id: string;
      readonly event: string;
      readonly length: number;
    }
  | { readonly kind: 'tooLong'; readonly limit: number };

export interface HeldText {
  readonly text: string;
  readonly lineBreak: '' | '\n' | '\r';
  readonly isDropping: boolean;
}

export interface ReadChunk {
  readonly blocks: readonly ParsedBlock[];
  readonly held: HeldText;
}

interface Field {
  readonly name: string;
  readonly value: string;
}

const LINE_BREAKS = /\r\n|\r/g;
const HELD_LIMIT = 1_000_000;
const BLANK_LINE = '\n\n';
const DEFAULT_EVENT = 'message';

export const NOTHING_HELD: HeldText = { text: '', lineBreak: '', isDropping: false };

function fieldOf(line: string): Field {
  const colon = line.indexOf(':');
  if (colon === -1) return { name: line, value: '' };
  const raw = line.slice(colon + 1);
  return { name: line.slice(0, colon), value: raw.startsWith(' ') ? raw.slice(1) : raw };
}

function valuesOf(fields: readonly Field[], name: string): string[] {
  return fields.filter((field) => field.name === name).map((field) => field.value);
}

function recordOf(text: string): Readonly<Record<string, unknown>> | null {
  try {
    const parsed: unknown = JSON.parse(text);
    if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) return null;
    return Object.fromEntries(Object.entries(parsed));
  } catch (error) {
    if (error instanceof SyntaxError) return null;
    throw error;
  }
}

function parseBlock(raw: string): ParsedBlock | null {
  const fields = raw.split('\n').map(fieldOf);
  const dataLines = valuesOf(fields, 'data');
  if (dataLines.length === 0) return null;
  const id = valuesOf(fields, 'id').pop() ?? '';
  const event = valuesOf(fields, 'event').pop() ?? DEFAULT_EVENT;
  const text = dataLines.join('\n');
  const payload = recordOf(text);
  if (payload === null) return { kind: 'malformed', id, event, length: text.length };
  return { kind: 'frame', frame: { id, event, data: payload } };
}

export function latestId(blocks: readonly ParsedBlock[], fallback: string): string {
  let latest = fallback;
  for (const block of blocks) {
    if (block.kind === 'frame' && block.frame.id !== '') latest = block.frame.id;
  }
  return latest;
}

function hold(text: string, fresh: string, lastBreak: '\n' | '\r'): HeldText {
  if (text === '' && fresh === '') return NOTHING_HELD;
  if (!fresh.endsWith('\n')) return { text: text + fresh, lineBreak: '', isDropping: false };
  return { text: text + fresh.slice(0, -1), lineBreak: lastBreak, isDropping: false };
}

function bounded(before: HeldText, held: HeldText): ReadChunk {
  const dropping: HeldText = { ...held, text: '', isDropping: true };
  if (before.isDropping) return { blocks: [], held: dropping };
  if (held.text.length < HELD_LIMIT) return { blocks: [], held };
  return { blocks: [{ kind: 'tooLong', limit: HELD_LIMIT }], held: dropping };
}

export function readChunk(held: HeldText, chunk: string): ReadChunk {
  const added = held.lineBreak + chunk;
  const fresh = added.replace(LINE_BREAKS, '\n');
  const lastBreak = added.endsWith('\r') ? '\r' : '\n';
  if (!fresh.includes(BLANK_LINE)) return bounded(held, hold(held.text, fresh, lastBreak));
  const end = fresh.lastIndexOf(BLANK_LINE) + BLANK_LINE.length;
  const whole = (held.text + fresh.slice(0, end)).split(BLANK_LINE);
  const pieces = held.isDropping ? whole.slice(1) : whole;
  return {
    blocks: pieces.map(parseBlock).filter((block) => block !== null),
    held: hold('', fresh.slice(end), lastBreak),
  };
}
