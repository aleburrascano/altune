import { suggestionsOptions } from '@features/search/core/queries';
import type { Suggestion } from '@features/search/core/searchQuery';
import { committableQuery, isSearchableQuery } from '@features/search/core/searchQuery';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useReportQueryFailure } from '@features/search/view/useDiscoverySignals';
import { usePerformAction } from '@shared/actions';
import type { BuiltEvent } from '@shared/telemetry';
import {
  beginSuggestRequested,
  continueSuggestionsShown,
  endSuggestionPicked,
  recordStarted,
  useTelemetry,
} from '@shared/telemetry';
import { useDebouncedValue } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useCallback, useEffect, useRef } from 'react';

const SUGGEST_SUBJECT = 'suggest';
const SUGGEST_DEBOUNCE_MS = 120;
const NO_SUGGESTIONS: readonly Suggestion[] = [];

interface SuggestJourney {
  readonly picked: (position: number) => BuiltEvent | undefined;
}

interface SuggestState {
  readonly query: string;
  readonly shown: boolean;
}

function useSuggestJourney({ query, shown }: SuggestState): SuggestJourney {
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

export interface SuggestBox {
  readonly suggestions: readonly Suggestion[];
  readonly pick: (picked: string) => void;
}

interface SuggestBoxInput {
  readonly text: string;
  readonly committed: string;
  readonly submit: (raw: string) => void;
}

export function useSuggestBox({ text, committed, submit }: SuggestBoxInput): SuggestBox {
  const { search } = useSearchPorts();
  const perform = usePerformAction();
  const asked = committableQuery(useDebouncedValue(text, SUGGEST_DEBOUNCE_MS));
  const suggestions = useQuery(suggestionsOptions(search, asked));
  useReportQueryFailure(suggestions.error, 'suggest');
  const typed = committableQuery(text);
  const showing = isSearchableQuery(typed) && typed !== committed;
  const journey = useSuggestJourney({
    query: showing && isSearchableQuery(asked) ? asked : '',
    shown: suggestions.isSuccess,
  });
  return {
    suggestions: showing ? (suggestions.data ?? NO_SUGGESTIONS) : NO_SUGGESTIONS,
    pick: (picked) => {
      const position =
        suggestions.data?.findIndex((suggestion) => suggestion.text === picked) ?? -1;
      const event = journey.picked(Math.max(position, 0));
      if (event !== undefined) perform('discover.suggestion.pick', event);
      submit(picked);
    },
  };
}
