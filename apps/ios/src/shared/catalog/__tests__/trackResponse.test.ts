import { expectType, type IsAssignable, type Not } from '@testing/typeAssertions';
import {
  type PlaylistResponse,
  ACQUISITION_STATUSES,
  parseAcquisitionStatus,
  type TrackResponse,
} from '@shared/catalog';

describe('trackResponse', () => {
  it('refuses a PlaylistResponse where a TrackResponse belongs', () => {
    expectType<Not<IsAssignable<PlaylistResponse, TrackResponse>>>();
  });

  it('lists the acquisition statuses', () => {
    expect(ACQUISITION_STATUSES).toEqual(['pending', 'ready', 'failed']);
  });

  it.each(ACQUISITION_STATUSES)('parseAcquisitionStatus keeps %p', (status) => {
    expect(parseAcquisitionStatus(status)).toBe(status);
  });

  it.each(['', 'READY', 'done', true, null, undefined, {}])(
    'parseAcquisitionStatus reads nothing from %p',
    (value) => {
      expect(parseAcquisitionStatus(value)).toBeNull();
    },
  );
});
