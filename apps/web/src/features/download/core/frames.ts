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
    };

export interface ParsedChunk {
  readonly blocks: readonly ParsedBlock[];
  readonly remainder: string;
  readonly lastEventId: string;
}

interface Field {
  readonly name: string;
  readonly value: string;
}

const LINE_BREAKS = /\r\n|\r/g;
const DEFAULT_EVENT = 'message';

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

function latestId(blocks: readonly ParsedBlock[], fallback: string): string {
  let latest = fallback;
  for (const block of blocks) {
    if (block.kind === 'frame' && block.frame.id !== '') latest = block.frame.id;
  }
  return latest;
}

function keepingHalfOfCrlf(remainder: string, text: string): string {
  return remainder !== '' && text.endsWith('\r') ? `${remainder.slice(0, -1)}\r` : remainder;
}

export function parseChunk(buffer: string, chunk: string, lastEventId: string): ParsedChunk {
  const text = buffer + chunk;
  const pieces = text.replace(LINE_BREAKS, '\n').split('\n\n');
  const remainder = keepingHalfOfCrlf(pieces.pop() ?? '', text);
  const blocks: ParsedBlock[] = [];
  for (const raw of pieces) {
    const block = parseBlock(raw);
    if (block !== null) blocks.push(block);
  }
  return { blocks, remainder, lastEventId: latestId(blocks, lastEventId) };
}
