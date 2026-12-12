import type { PrefsStorage } from '@shared/devicePrefs';
import { warn } from '@shared/log';
import type {
  BuiltEvent,
  ClientErrorSource,
  InteractionFacts,
  Journey,
  Telemetry,
} from '@shared/telemetry';
import {
  beginAppBackgrounded,
  beginAppForegrounded,
  beginProcessStarted,
  beginSessionStarted,
  buildPageHidden,
  buildUserDayEnded,
  endAppUsable,
  endFirstFrame,
  endSessionEnded,
} from '@shared/telemetry';
import { wallNow } from '@shared/timing';

type CrashKind = 'js_fatal' | 'error_boundary';

interface DayRecord {
  readonly day: string;
  readonly crash: CrashKind | null;
}

interface VisibilityHost {
  readonly visibilityState: string;
  addEventListener(type: string, listener: () => void): void;
  removeEventListener(type: string, listener: () => void): void;
}

export interface AppLifecycleDeps {
  readonly telemetry: Pick<Telemetry, 'journeyEnv' | 'record'>;
  readonly document: VisibilityHost;
  readonly storage: PrefsStorage;
  readonly frames: (run: () => void) => void;
  readonly online: () => boolean;
  readonly today: () => string;
  readonly path: () => string;
  readonly interactions: () => InteractionFacts | undefined;
}

export interface AppLifecycle {
  readonly firstFrame: () => void;
  readonly usable: () => void;
  readonly crashed: (source: ClientErrorSource) => void;
  readonly signedIn: () => void;
  readonly signedOut: () => void;
  readonly dispose: () => void;
}

export function localDay(): string {
  const now = new Date(wallNow());
  return `${String(now.getFullYear())}-${String(now.getMonth() + 1)}-${String(now.getDate())}`;
}

const DAY_KEY = 'altune.lifecycle.day';

function crashKindOf(source: ClientErrorSource): CrashKind | null {
  if (source === 'uncaught' || source === 'unhandled_rejection') return 'js_fatal';
  return source === 'boundary' ? 'error_boundary' : null;
}

function readDay(storage: PrefsStorage): DayRecord | null {
  const text = storage.read(DAY_KEY);
  if (text === null) return null;
  try {
    const parsed: unknown = JSON.parse(text);
    if (typeof parsed !== 'object' || parsed === null) return null;
    const day = 'day' in parsed ? parsed.day : undefined;
    const crash = 'crash' in parsed ? parsed.crash : undefined;
    if (typeof day !== 'string') return null;
    if (crash === 'js_fatal' || crash === 'error_boundary') return { day, crash };
    return { day, crash: null };
  } catch (error) {
    warn('[lifecycle] the saved day record is unreadable', error);
    return null;
  }
}

export function createAppLifecycle(deps: AppLifecycleDeps): AppLifecycle {
  const { telemetry, document, storage } = deps;
  const env = telemetry.journeyEnv;
  const launch = beginProcessStarted(env, { offline: !deps.online() });
  const launchUsable = launch.journey.fork();
  telemetry.record(launch.event);

  let signedIn = false;
  let session: Journey<'session_started'> | undefined;
  let sessionCrash: CrashKind | null = null;
  let away: { journey: Journey<'app_backgrounded'>; path: string } | undefined;
  let pageHiddenSent = false;
  let day: DayRecord | null = null;

  function send(event: BuiltEvent | undefined): void {
    if (event !== undefined) telemetry.record(event);
  }

  function startSession(): void {
    if (!signedIn || session !== undefined) return;
    sessionCrash = null;
    const started = beginSessionStarted(env);
    session = started.journey;
    telemetry.record(started.event);
  }

  function endSession(): void {
    if (session === undefined) return;
    const ended = session;
    session = undefined;
    send(endSessionEnded(ended, { crashed: sessionCrash !== null, crash_kind: sessionCrash }));
  }

  function checkDay(): void {
    const today = deps.today();
    const stored = readDay(storage);
    if (stored !== null && stored.day !== today) {
      telemetry.record(
        buildUserDayEnded({ crashed: stored.crash !== null, crash_kind: stored.crash }),
      );
    }
    day = stored !== null && stored.day === today ? stored : { day: today, crash: null };
    storage.write(DAY_KEY, JSON.stringify(day));
  }

  function sendPageHidden(): void {
    if (pageHiddenSent || !signedIn) return;
    pageHiddenSent = true;
    const worst = deps.interactions();
    telemetry.record(
      buildPageHidden(
        worst === undefined
          ? { interacted: false }
          : {
              interacted: true,
              inp_ms: worst.interactionMs,
              input_delay_ms: worst.inputDelayMs,
              processing_duration_ms: worst.processingMs,
              presentation_delay_ms: worst.presentationDelayMs,
            },
      ),
    );
  }

  function onVisibility(): void {
    if (!signedIn) return;
    if (document.visibilityState === 'hidden') {
      sendPageHidden();
      const left = beginAppBackgrounded(env);
      away = { journey: left.journey, path: deps.path() };
      telemetry.record(left.event);
      endSession();
      return;
    }
    const returned = beginAppForegrounded(env);
    const left = away;
    away = undefined;
    telemetry.record(returned.event);
    startSession();
    deps.frames(() => {
      send(endAppUsable(returned.journey, { usable: true }));
      if (left !== undefined) {
        send(endAppUsable(left.journey, { usable: true, same_screen: left.path === deps.path() }));
      }
    });
  }

  document.addEventListener('visibilitychange', onVisibility);

  return {
    firstFrame: () => {
      deps.frames(() => {
        send(endFirstFrame(launch.journey));
      });
    },
    usable: () => {
      send(endAppUsable(launchUsable, { usable: true }));
    },
    crashed: (source) => {
      const kind = crashKindOf(source);
      if (kind === null) return;
      sessionCrash = kind;
      if (day !== null) {
        day = { day: day.day, crash: kind };
        storage.write(DAY_KEY, JSON.stringify(day));
      }
    },
    signedIn: () => {
      if (signedIn) return;
      signedIn = true;
      checkDay();
      startSession();
    },
    signedOut: () => {
      signedIn = false;
      session = undefined;
      away = undefined;
    },
    dispose: () => {
      document.removeEventListener('visibilitychange', onVisibility);
    },
  };
}
