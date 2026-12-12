import type { Journey } from '@shared/telemetry';
import { endScreenContentVisible, useTelemetry } from '@shared/telemetry';
import { useCallback, useEffect, useRef } from 'react';
import { useLocation } from 'react-router-dom';

export interface NavTaps {
  readonly revisit: (path: string) => boolean;
  readonly started: (journey: Journey<'nav_tapped'>, path: string) => void;
}

export function useNavTaps(): NavTaps {
  const { pathname } = useLocation();
  const telemetry = useTelemetry();
  const pending = useRef<Journey<'nav_tapped'> | null>(null);
  const seen = useRef<Set<string>>(new Set());

  const finish = useCallback(() => {
    const journey = pending.current;
    if (journey === null) return;
    pending.current = null;
    requestAnimationFrame(() => {
      const event = endScreenContentVisible(journey);
      if (event !== undefined) telemetry.record(event);
    });
  }, [telemetry]);

  useEffect(() => {
    seen.current.add(pathname);
    finish();
  }, [pathname, finish]);

  const revisit = useCallback((path: string) => seen.current.has(path), []);
  const started = useCallback(
    (journey: Journey<'nav_tapped'>, path: string) => {
      pending.current = journey;
      if (path === pathname) finish();
    },
    [pathname, finish],
  );
  return { revisit, started };
}
