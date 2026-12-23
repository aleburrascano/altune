import { waitMsOf } from '@shared/failure';
import { describe, expect, it } from 'vitest';

const NOW = Date.parse('2015-10-21T07:28:00Z');

describe('the wait in a Retry-After header', () => {
  it.each([
    { what: 'whole seconds', header: '45', waitMs: 45_000 },
    { what: 'seconds with spaces around them', header: ' 7 ', waitMs: 7_000 },
    { what: 'more than five minutes, uncut', header: '600', waitMs: 600_000 },
    { what: 'a date that is ahead', header: 'Wed, 21 Oct 2015 07:28:30 GMT', waitMs: 30_000 },
    { what: 'a date that has passed', header: 'Wed, 21 Oct 2015 07:27:00 GMT', waitMs: 0 },
  ])('is read from $what', ({ header, waitMs }) => {
    expect(waitMsOf(header, NOW)).toBe(waitMs);
  });

  it.each([null, '', 'soon'])('is not known from %j', (header) => {
    expect(waitMsOf(header, NOW)).toBeUndefined();
  });
});
