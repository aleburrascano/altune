import type { LibraryTrack, TrackFacts } from '@features/library/core/types';
import { strings } from '@generated/strings';
import { formatBytes, formatDate, formatDuration } from '@shared/ui';

export interface DetailRow {
  readonly key: string;
  readonly label: string;
  readonly value: string;
}

function lengthText(measured: number | null, target: number | null): string | null {
  if (measured !== null && target !== null) {
    return strings.library.track.details.length.body({
      measured: formatDuration(measured),
      expected: formatDuration(target),
    });
  }
  const only = measured ?? target;
  return only === null ? null : formatDuration(only);
}

export function trackRows(track: LibraryTrack): readonly DetailRow[] {
  const rows: DetailRow[] = [];
  if (track.album !== null) {
    rows.push({
      key: 'album',
      label: strings.library.track.details.album.title,
      value: track.album,
    });
  }
  if (track.genre !== null && track.genre !== '') {
    rows.push({
      key: 'genre',
      label: strings.library.track.details.genre.title,
      value: track.genre,
    });
  }
  rows.push({
    key: 'added',
    label: strings.library.track.details.added.title,
    value: formatDate(track.addedAt),
  });
  const reason = track.failureMessage ?? track.failureReason;
  if (track.status === 'failed' && reason !== null && reason !== '') {
    rows.push({
      key: 'failure',
      label: strings.library.track.details.failure.title,
      value: reason,
    });
  }
  return rows;
}

export function factRows(facts: TrackFacts): readonly DetailRow[] {
  const rows: DetailRow[] = [
    {
      key: 'downloaded',
      label: strings.library.track.details.downloaded.title,
      value: formatDate(facts.completedAt),
    },
  ];
  const length = lengthText(facts.measuredSeconds, facts.targetSeconds);
  if (length !== null) {
    rows.push({ key: 'length', label: strings.library.track.details.length.title, value: length });
  }
  if (facts.codec !== null && facts.codec !== '') {
    rows.push({
      key: 'codec',
      label: strings.library.track.details.codec.title,
      value: facts.codec,
    });
  }
  if (facts.kbps !== null) {
    rows.push({
      key: 'bitrate',
      label: strings.library.track.details.bitrate.title,
      value: strings.library.track.details.bitrate.body({ kbps: facts.kbps }),
    });
  }
  if (facts.storedBytes !== null) {
    rows.push({
      key: 'size',
      label: strings.library.track.details.size.title,
      value: formatBytes(facts.storedBytes),
    });
  }
  return rows;
}
