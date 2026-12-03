import { nowIso, wallNow } from '@shared/timing';

describe('wallClock', () => {
  afterEach(() => {
    jest.useRealTimers();
  });

  it('reads the current time in milliseconds', () => {
    jest.useFakeTimers().setSystemTime(new Date('2026-03-04T05:06:07.000Z'));

    expect(wallNow()).toBe(Date.parse('2026-03-04T05:06:07.000Z'));
  });

  it('formats the current time as an ISO string', () => {
    jest.useFakeTimers().setSystemTime(new Date('2026-03-04T05:06:07.890Z'));

    expect(nowIso()).toBe('2026-03-04T05:06:07.890Z');
  });
});
