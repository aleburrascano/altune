import { describe, expect, it } from 'vitest';
import { ApiError } from '@shared/failure';
import {
  libraryAddEvent,
  listenEvent,
  resultClickedEvent,
  searchDegradedEvent,
  searchFailedEvent,
  wrongAlbumPayload,
} from '@shared/telemetry/core/discoveryEvents';
import type {
  ListenSignalType,
  ListenedTrack,
  QueryFailureSource,
  RankedResult,
  TappedResult,
} from '@shared/telemetry/core/discoveryEvents';
import {
  fieldsAt,
  listAt,
  namedCases,
  numberAt,
  textAt,
  textOrNullAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type { Fields } from '@shared/telemetry/__tests__/sharedCases';

function discoveryCases(key: string): (readonly [string, Fields])[] {
  return namedCases('discovery-events.json', key);
}
const NOT_FOUND = -1;
const FAILURE_SOURCES: readonly QueryFailureSource[] = [
  'search',
  'unreleased_search',
  'suggest',
  'history',
  'record_history',
  'clear_history',
];
const LISTEN_TYPES: readonly ListenSignalType[] = ['play', 'skip', 'completed'];

function oneOfList<T extends string>(allowed: readonly T[], text: string): T {
  const found = allowed.find((item) => item === text);
  if (found === undefined) throw new Error(`unknown value ${text}`);
  return found;
}

function rankedOf(row: Fields): RankedResult {
  return {
    kind: textAt(row, 'kind'),
    provider: textOrNullAt(row, 'provider'),
    externalId: textOrNullAt(row, 'externalId'),
    resultSignature: textOrNullAt(row, 'resultSignature'),
  };
}

function tappedOf(row: Fields): TappedResult {
  return {
    ...rankedOf(row),
    title: textAt(row, 'title'),
    subtitle: textOrNullAt(row, 'subtitle'),
    confidence: textOrNullAt(row, 'confidence'),
  };
}

function numberOrNullAt(row: Fields, key: string): number | null {
  return row[key] === null ? null : numberAt(row, key);
}

function errorOf(spec: Fields): unknown {
  const kind = textAt(spec, 'kind');
  if (kind === 'api') {
    const id = textOrNullAt(spec, 'correlationId');
    return new ApiError(numberAt(spec, 'status'), 'refused', undefined, id ?? undefined);
  }
  if (kind === 'cancelled')
    return Object.assign(new Error('cancelled'), { name: 'CancelledError' });
  return new Error('boom');
}

describe('result_clicked: the cases shared with the Swift app', () => {
  it.each(discoveryCases('resultClicked'))('%s', (_name, row) => {
    const event = resultClickedEvent(
      textOrNullAt(row, 'searchId'),
      tappedOf(fieldsAt(row, 'tapped')),
      numberAt(row, 'rowPosition'),
      listAt(row, 'ranked').map(rankedOf),
    );

    expect(event).toEqual(row['expect']);
  });
});

describe('the rank of a tapped result: the cases shared with the Swift app', () => {
  it.each(discoveryCases('rank'))('%s', (_name, row) => {
    const tapped = {
      ...rankedOf(fieldsAt(row, 'tapped')),
      title: 't',
      subtitle: null,
      confidence: null,
    };

    const event = resultClickedEvent(null, tapped, NOT_FOUND, listAt(row, 'ranked').map(rankedOf));

    expect(event.payload?.['position']).toBe(numberAt(row, 'expect'));
  });
});

describe('library_add: the cases shared with the Swift app', () => {
  it.each(discoveryCases('libraryAdd'))('%s', (_name, row) => {
    const added = fieldsAt(row, 'added');

    const event = libraryAddEvent(textOrNullAt(row, 'searchId'), {
      title: textAt(added, 'title'),
      artist: textAt(added, 'artist'),
      album: textOrNullAt(added, 'album'),
      year: numberOrNullAt(added, 'year'),
      resultSignature: textOrNullAt(added, 'resultSignature'),
    });

    expect(event).toEqual(row['expect']);
  });
});

describe('the wrong_album payload: the cases shared with the Swift app', () => {
  it.each(discoveryCases('wrongAlbum'))('%s', (_name, row) => {
    const report = fieldsAt(row, 'report');

    const payload = wrongAlbumPayload({
      kind: textAt(report, 'kind'),
      title: textAt(report, 'title'),
      subtitle: textOrNullAt(report, 'subtitle'),
      album: textOrNullAt(report, 'album'),
      resultSignature: textOrNullAt(report, 'resultSignature'),
    });

    expect(payload).toEqual(row['expect']);
  });
});

describe('search_failed: the cases shared with the Swift app', () => {
  it.each(discoveryCases('searchFailed'))('%s', (_name, row) => {
    const event = searchFailedEvent(
      errorOf(fieldsAt(row, 'error')),
      oneOfList(FAILURE_SOURCES, textAt(row, 'source')),
    );

    expect(event).toEqual(row['expect']);
  });
});

describe('search_degraded: the cases shared with the Swift app', () => {
  it.each(discoveryCases('searchDegraded'))('%s', (_name, row) => {
    const providers = listAt(row, 'providers').map((provider) => ({
      provider: textAt(provider, 'provider'),
      status: textAt(provider, 'status'),
    }));

    const event = searchDegradedEvent(
      textOrNullAt(row, 'searchId'),
      numberAt(row, 'resultCount'),
      providers,
    );

    expect(event).toEqual(row['expect']);
  });
});

describe('play, skip and completed: the cases shared with the Swift app', () => {
  it.each(discoveryCases('listen'))('%s', (_name, row) => {
    const spec = fieldsAt(row, 'track');
    const track: ListenedTrack = {
      title: textAt(spec, 'title'),
      artist: textAt(spec, 'artist'),
      sourceKind: textAt(spec, 'sourceKind') === 'preview' ? 'preview' : 'library',
      trackId: textOrNullAt(spec, 'trackId'),
      surface: textOrNullAt(spec, 'surface'),
      resultSignature: textOrNullAt(spec, 'resultSignature'),
      searchId: textOrNullAt(spec, 'searchId'),
    };

    const event = listenEvent(
      oneOfList(LISTEN_TYPES, textAt(row, 'type')),
      track,
      numberOrNullAt(row, 'dwellMs'),
    );

    expect(event).toEqual(row['expect']);
  });
});
