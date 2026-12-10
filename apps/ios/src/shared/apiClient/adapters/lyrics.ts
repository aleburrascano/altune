import { signalInit, withQuery, type ApiClient } from '@shared/apiClient/adapters/http';
import type { WireSchemas as Schemas } from '@shared/wire';
import {
  asNumber,
  asRecord,
  asString,
  conformsTo,
  parseArray,
} from '@shared/apiClient/core/wireDecoders';

const asWireLine = conformsTo<Schemas['SyncedLineDTO']>();
const asWireLyrics = conformsTo<Omit<Schemas['LyricsResponseDTO'], 'degraded'>>();

export type SyncedLine = Schemas['SyncedLineDTO'];

export type LyricsResponse = Omit<Schemas['LyricsResponseDTO'], 'degraded'>;

function parseSyncedLine(value: unknown, at: string): SyncedLine {
  const r = asRecord(value, at);
  return asWireLine({
    timecode: asString(r.timecode, `${at}.timecode`),
    line: asString(r.line, `${at}.line`),
    milliseconds: asNumber(r.milliseconds, `${at}.milliseconds`),
    duration: asNumber(r.duration, `${at}.duration`),
  });
}

function parseSyncedLines(r: Record<string, unknown>, at: string): readonly SyncedLine[] {
  if (r.synced_lines == null) return [];
  return parseArray(r.synced_lines, `${at}.synced_lines`, parseSyncedLine);
}

function parseWriters(r: Record<string, unknown>, at: string): readonly string[] {
  if (r.writers == null) return [];
  return parseArray(r.writers, `${at}.writers`, asString);
}

function parseLyricsResponse(value: unknown, at = 'LyricsResponse'): LyricsResponse {
  const r = asRecord(value, at);
  return asWireLyrics({
    plain: asString(r.plain, `${at}.plain`),
    synced_lines: parseSyncedLines(r, at),
    writers: parseWriters(r, at),
    copyright: asString(r.copyright, `${at}.copyright`),
  });
}

interface LyricsParams {
  title: string;
  subtitle?: string | null | undefined;
}

export function createLyricsApi({ apiFetch }: Pick<ApiClient, 'apiFetch'>) {
  async function getLyrics(params: LyricsParams, signal?: AbortSignal): Promise<LyricsResponse> {
    const qs = new URLSearchParams({ title: params.title });
    if (params.subtitle != null && params.subtitle.length > 0) {
      qs.set('subtitle', params.subtitle);
    }
    return parseLyricsResponse(
      await apiFetch(withQuery('/v1/discovery/lyrics', qs), signalInit(signal)),
    );
  }

  return { getLyrics };
}
