import { appLoadedAt, nowIso, wallNow } from '@shared/timing';

const FIVE_SECONDS_MS = 5000;

describe('wallClock', () => {
  afterEach(() => {
    jest.useRealTimers();
  });

  it('reads the current time in milliseconds', () => {
    jest.useFakeTimers().setSystemTime(new Date('2026-03-04T05:06:07.000Z'));

    expect(wallNow()).toBe(Date.parse('2026-03-04T05:06:07.000Z'));
  });

  it('stamps when the app code was loaded, once, no later than now', () => {
    const loadedAt = appLoadedAt();
    jest.useFakeTimers().setSystemTime(loadedAt + FIVE_SECONDS_MS);

    expect(appLoadedAt()).toBe(loadedAt);
    expect(wallNow() - appLoadedAt()).toBe(FIVE_SECONDS_MS);
  });

  it('formats the current time as an ISO string', () => {
    jest.useFakeTimers().setSystemTime(new Date('2026-03-04T05:06:07.890Z'));

    expect(nowIso()).toBe('2026-03-04T05:06:07.890Z');
  });
});
