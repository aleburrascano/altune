import { isRecord } from '@shared/apiClient';
import { warn } from '@shared/log';

export interface ServerEvent {
  id: string;
  type: string;
  data: Record<string, unknown>;
}

class MalformedSSEEventError extends Error {
  readonly eventId: string;
  readonly eventType: string;
  readonly payloadLength: number;

  constructor(eventId: string, eventType: string, payloadLength: number) {
    super(
      `malformed SSE event payload (type=${eventType}, id=${eventId || '<none>'}, length=${payloadLength})`,
    );
    this.name = 'MalformedSSEEventError';
    this.eventId = eventId;
    this.eventType = eventType;
    this.payloadLength = payloadLength;
  }
}

interface WireField {
  name: string;
  value: string;
}

function fieldOf(line: string): WireField {
  const colon = line.indexOf(':');
  const raw = line.substring(colon + 1);
  return { name: line.substring(0, colon), value: raw.startsWith(' ') ? raw.substring(1) : raw };
}

export type ParsedBlock = ServerEvent | MalformedSSEEventError;

interface ParsedChunk {
  blocks: readonly ParsedBlock[];
  remainder: string;
  lastEventId: string;
}

export function isServerEvent(block: ParsedBlock): block is ServerEvent {
  return !(block instanceof MalformedSSEEventError);
}

const CRLF_PATTERN = /\r\n/g;
const BARE_CR_PATTERN = /\r/g;

function withUnixLineEndings(text: string): string {
  return text.replace(CRLF_PATTERN, '\n').replace(BARE_CR_PATTERN, '\n');
}

interface BlockFields {
  id: string;
  type: string;
  dataLines: readonly string[];
}

function valuesOf(fields: readonly WireField[], name: string): string[] {
  const values: string[] = [];
  for (const field of fields) {
    if (field.name === name) values.push(field.value);
  }
  return values;
}

function collectFields(block: string): BlockFields {
  const fields = block.split('\n').map(fieldOf);
  return {
    id: valuesOf(fields, 'id').pop() ?? '',
    type: valuesOf(fields, 'event').pop() ?? 'message',
    dataLines: valuesOf(fields, 'data'),
  };
}

function parsedObject(payload: string): Record<string, unknown> | null {
  try {
    const parsed: unknown = JSON.parse(payload);
    return isRecord(parsed) ? parsed : null;
  } catch (error) {
    warn('[events] dropped a frame with a malformed payload', error);
    return null;
  }
}

function parsePayload(id: string, type: string, payload: string): ParsedBlock {
  const fields = parsedObject(payload);
  return fields === null
    ? new MalformedSSEEventError(id, type, payload.length)
    : { id, type, data: fields };
}

function parseBlock(block: string): ParsedBlock | null {
  const { id, type, dataLines } = collectFields(block);
  if (dataLines.length === 0) return null;
  return parsePayload(id, type, dataLines.join('\n'));
}

function latestEventId(blocks: readonly ParsedBlock[], fallback: string): string {
  let latest = fallback;
  for (const block of blocks) {
    if (isServerEvent(block) && block.id) latest = block.id;
  }
  return latest;
}

export function parseChunk(buffer: string, chunk: string, lastEventId: string): ParsedChunk {
  const rawBlocks = (buffer + withUnixLineEndings(chunk)).split('\n\n');
  const remainder = rawBlocks.pop() ?? '';
  const blocks: ParsedBlock[] = [];
  for (const raw of rawBlocks) {
    const block = parseBlock(raw);
    if (block !== null) blocks.push(block);
  }
  return { blocks, remainder, lastEventId: latestEventId(blocks, lastEventId) };
}
