import type { PrefsStorage } from '@shared/devicePrefs';
import type { ClientEvent } from '@shared/telemetry';
import { describe, expect, it } from 'vitest';
import { createAppLifecycle } from '@/web/wiring/appLifecycle';

const DAY_KEY = 'altune.lifecycle.day';

type Listener = () => void;
type Visibility = 'hidden' | 'visible';

const BEFORE_FIRST_FRAME_MS = 120;
const BEFORE_USABLE_MS = 380;
const LAUNCH_TO_USABLE_MS = BEFORE_FIRST_FRAME_MS + BEFORE_USABLE_MS;
const SESSION_MS = 5000;
const AWAY_MS = 60_000;
const BACK_TO_USABLE_MS = 40;
const ONE_PAGE_HIDDEN = 1;
const TWO_ENDS = 2;
const FIRST = 0;
const SECOND = 1;
const THIRD = 2;
const FIFTH = 4;

interface Page {
  visibilityState: string;
  addEventListener: (type: string, listener: Listener) => void;
  removeEventListener: (type: string, listener: Listener) => void;
}

interface FakePage {
  readonly page: Page;
  readonly change: (state: Visibility) => void;
  readonly count: () => number;
}

interface FakeStorage extends PrefsStorage {
  readonly value: () => string | null;
}

interface RigOptions {
  readonly day?: string;
  readonly storedDay?: string;
  readonly path?: () => string;
}

interface Rig {
  readonly events: ClientEvent[];
  readonly lifecycle: ReturnType<typeof createAppLifecycle>;
  readonly page: FakePage;
  readonly storage: FakeStorage;
  readonly advance: (ms: number) => void;
  readonly flushFrames: () => void;
}

function fakePage(): FakePage {
  const listeners = new Set<Listener>();
  const page: Page = {
    visibilityState: 'visible',
    addEventListener: (_type, listener) => {
      listeners.add(listener);
    },
    removeEventListener: (_type, listener) => {
      listeners.delete(listener);
    },
  };
  return {
    page,
    change: (state) => {
      page.visibilityState = state;
      listeners.forEach((listener) => {
        listener();
      });
    },
    count: () => listeners.size,
  };
}

function fakeStorage(initial: string | undefined): FakeStorage {
  const held = new Map<string, string>();
  if (initial !== undefined) held.set(DAY_KEY, initial);
  return {
    read: (key) => held.get(key) ?? null,
    write: (key, value) => {
      held.set(key, value);
    },
    value: () => held.get(DAY_KEY) ?? null,
  };
}

function rig(options: RigOptions = {}): Rig {
  const events: ClientEvent[] = [];
  const page = fakePage();
  const storage = fakeStorage(options.storedDay);
  let now = 0;
  let next = 0;
  const frames: (() => void)[] = [];
  const lifecycle = createAppLifecycle({
    telemetry: {
      journeyEnv: {
        nowMs: () => now,
        newCorrelationId: () => {
          next += 1;
          return `journey-${String(next)}`;
        },
      },
      record: (event) => events.push(event),
    },
    document: page.page,
    storage,
    frames: (run) => frames.push(run),
    online: () => true,
    today: () => options.day ?? '2026-12-11',
    path: options.path ?? (() => '/'),
    interactions: () => undefined,
  });
  return {
    events,
    lifecycle,
    page,
    storage,
    advance: (ms) => {
      now += ms;
    },
    flushFrames: () => {
      frames.splice(FIRST).forEach((run) => {
        run();
      });
    },
  };
}

function types(events: readonly ClientEvent[]): string[] {
  return events.map((event) => event.type);
}

describe('the app lifecycle', () => {
  it('sends process_started at once, then first_frame and app_usable under the launch id with the time since the start', () => {
    const { events, lifecycle, advance, flushFrames } = rig();
    expect(types(events)).toEqual(['process_started']);
    expect(events[FIRST]?.payload).toMatchObject({ offline: false });

    advance(BEFORE_FIRST_FRAME_MS);
    lifecycle.firstFrame();
    flushFrames();
    advance(BEFORE_USABLE_MS);
    lifecycle.usable();
    lifecycle.usable();

    expect(types(events)).toEqual(['process_started', 'first_frame', 'app_usable']);
    expect(events.map((event) => event.correlation_id ?? event.payload?.correlation_id)).toEqual([
      'journey-1',
      'journey-1',
      'journey-1',
    ]);
    expect(events[SECOND]?.payload).toMatchObject({ elapsed_ms: BEFORE_FIRST_FRAME_MS });
    expect(events[THIRD]?.payload).toMatchObject({ elapsed_ms: LAUNCH_TO_USABLE_MS, usable: true });
  });

  it('sends nothing for the foreground while nobody is signed in, and dispose stops listening', () => {
    const { events, page, lifecycle } = rig();
    page.change('hidden');
    page.change('visible');
    expect(types(events)).toEqual(['process_started']);
    lifecycle.dispose();
    expect(page.count()).toBe(FIRST);
  });

  it('starts a session when a person is signed in and ends it, crashed or not, when the page is hidden', () => {
    const { events, lifecycle, page, advance } = rig();
    lifecycle.signedIn();
    advance(SESSION_MS);
    lifecycle.crashed('boundary');
    lifecycle.crashed('query');
    page.change('hidden');

    expect(types(events)).toEqual([
      'process_started',
      'session_started',
      'page_hidden',
      'app_backgrounded',
      'session_ended',
    ]);
    expect(events[FIFTH]?.payload).toMatchObject({ crashed: true, crash_kind: 'error_boundary' });
    expect(events[THIRD]?.payload).toMatchObject({ interacted: false });
  });

  it('ends app_foregrounded and app_backgrounded with app_usable, noting whether the screen is the same', () => {
    let path = '/library';
    const { events, lifecycle, page, advance, flushFrames } = rig({ path: () => path });
    lifecycle.signedIn();
    page.change('hidden');
    advance(AWAY_MS);
    path = '/search';
    page.change('visible');
    advance(BACK_TO_USABLE_MS);
    flushFrames();

    const usable = events.filter((event) => event.type === 'app_usable');
    expect(types(events)).toContain('app_foregrounded');
    expect(usable).toHaveLength(TWO_ENDS);
    expect(usable[FIRST]?.payload).toMatchObject({ usable: true, elapsed_ms: BACK_TO_USABLE_MS });
    expect(usable[SECOND]?.payload).toMatchObject({
      same_screen: false,
      elapsed_ms: AWAY_MS + BACK_TO_USABLE_MS,
    });
    expect(types(events).filter((type) => type === 'session_started')).toHaveLength(TWO_ENDS);
  });

  it('sends page_hidden once per page load', () => {
    const { events, lifecycle, page } = rig();
    lifecycle.signedIn();
    page.change('hidden');
    page.change('visible');
    page.change('hidden');
    expect(types(events).filter((type) => type === 'page_hidden')).toHaveLength(ONE_PAGE_HIDDEN);
  });

  it('sends user_day_ended with the crash of the day that passed, once, when a new day starts signed in', () => {
    const stored = JSON.stringify({ day: '2026-12-10', crash: 'js_fatal' });
    const { events, lifecycle, storage } = rig({ storedDay: stored });
    lifecycle.signedIn();
    lifecycle.signedIn();

    const ended = events.filter((event) => event.type === 'user_day_ended');
    expect(ended).toHaveLength(ONE_PAGE_HIDDEN);
    expect(ended[FIRST]?.payload).toMatchObject({ crashed: true, crash_kind: 'js_fatal' });
    expect(storage.value()).toBe(JSON.stringify({ day: '2026-12-11', crash: null }));
  });

  it('sends no user_day_ended on the first day, and keeps a crash for the day it came in', () => {
    const { events, lifecycle, storage } = rig();
    lifecycle.signedIn();
    lifecycle.crashed('uncaught');
    expect(types(events)).not.toContain('user_day_ended');
    expect(storage.value()).toBe(JSON.stringify({ day: '2026-12-11', crash: 'js_fatal' }));
  });

  it('treats an unreadable day record as none', () => {
    const { events, lifecycle } = rig({ storedDay: 'not json' });
    lifecycle.signedIn();
    expect(types(events)).not.toContain('user_day_ended');
  });
});
