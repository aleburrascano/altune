import type { BuiltEvent } from '@shared/telemetry';
import {
  beginSuggestRequested,
  continueSuggestionsShown,
  endSuggestionPicked,
  recordStarted,
  useTelemetry,
} from '@shared/telemetry';
import { useCallback, useEffect, useRef } from 'react';

const SUGGEST_SUBJECT = 'suggest';

export interface SuggestJourney {
  readonly picked: (position: number) => BuiltEvent | undefined;
}

interface SuggestState {
  readonly query: string;
  readonly shown: boolean;
}

export function useSuggestJourney({ query, shown }: SuggestState): SuggestJourney {
  const telemetry = useTelemetry();
  const requestedFor = useRef<string | null>(null);
  const shownFor = useRef<string | null>(null);

  useEffect(() => {
    if (query === '' || requestedFor.current === query) return;
    requestedFor.current = query;
    shownFor.current = null;
    recordStarted(telemetry, beginSuggestRequested(telemetry.journeyEnv), SUGGEST_SUBJECT);
  }, [query, telemetry]);

  useEffect(() => {
    if (!shown || query === '' || requestedFor.current !== query || shownFor.current === query) {
      return;
    }
    shownFor.current = query;
    const requested = telemetry.journeys.take('suggest_requested', SUGGEST_SUBJECT);
    if (requested === undefined) return;
    recordStarted(
      telemetry,
      continueSuggestionsShown(requested, telemetry.journeyEnv),
      SUGGEST_SUBJECT,
    );
  }, [query, shown, telemetry]);

  const picked = useCallback(
    (position: number): BuiltEvent | undefined => {
      const showing = telemetry.journeys.take('suggestions_shown', SUGGEST_SUBJECT);
      if (showing === undefined) return undefined;
      return endSuggestionPicked(showing, { picked: true, picked_position: position });
    },
    [telemetry],
  );

  return { picked };
}
