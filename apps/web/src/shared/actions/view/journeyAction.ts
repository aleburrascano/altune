import { usePerformAction } from '@shared/actions/view/usePerformAction';
import type {
  ActionName,
  BuiltEvent,
  ClientEventType,
  Journey,
  JourneyEnv,
} from '@shared/telemetry';
import { useTelemetry } from '@shared/telemetry';
import { useCallback } from 'react';

interface Begun<Start extends ClientEventType> {
  readonly journey: Journey<Start>;
  readonly event: BuiltEvent;
}

export type PerformJourney = <Start extends ClientEventType>(
  action: ActionName,
  begin: (env: JourneyEnv) => Begun<Start>,
) => Journey<Start>;

export function useJourneyAction(): PerformJourney {
  const telemetry = useTelemetry();
  const perform = usePerformAction();
  return useCallback(
    (action, begin) => {
      const started = begin(telemetry.journeyEnv);
      perform(action, started.event);
      return started.journey;
    },
    [telemetry, perform],
  );
}
