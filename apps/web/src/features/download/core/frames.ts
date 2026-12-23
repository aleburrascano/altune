interface FrameHead {
  readonly id: string;
  readonly event: string;
}

export interface ServerFrame extends FrameHead {
  readonly data: Readonly<Record<string, unknown>>;
}

export type ParsedBlock =
  | { readonly kind: 'frame'; readonly frame: ServerFrame }
  | (FrameHead & { readonly kind: 'malformed'; readonly length: number })
  | (FrameHead & { readonly kind: 'tooLong'; readonly limit: number });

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
const MAX_FRAME_CHARS = 1_000_000;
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

function fieldsOf(raw: string): readonly Field[] {
  return raw.split('\n').map(fieldOf);
}

function headOf(fields: readonly Field[]): FrameHead {
  return {
    id: valuesOf(fields, 'id').pop() ?? '',
    event: valuesOf(fields, 'event').pop() ?? DEFAULT_EVENT,
  };
}

function tooLong(head: FrameHead): ParsedBlock {
  return { kind: 'tooLong', ...head, limit: MAX_FRAME_CHARS };
}

function parseBlock(raw: string): ParsedBlock | null {
  const fields = fieldsOf(raw);
  const head = headOf(fields);
  if (raw.length >= MAX_FRAME_CHARS) return tooLong(head);
  const dataLines = valuesOf(fields, 'data');
  if (dataLines.length === 0) return null;
  const text = dataLines.join('\n');
  const payload = recordOf(text);
  if (payload === null) return { kind: 'malformed', ...head, length: text.length };
  return { kind: 'frame', frame: { ...head, data: payload } };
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
  if (held.text.length < MAX_FRAME_CHARS) return { blocks: [], held };
  return { blocks: [tooLong(headOf(fieldsOf(held.text)))], held: dropping };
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
