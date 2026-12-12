import {
  isCancelledLink,
  linkFailureText,
  oauthFailureCause,
} from '@features/account/core/authLink';
import type { LinkOutcome } from '@features/account/core/linkCompleter';
import type { LinkRun } from '@features/account/ports/accountFlows';
import type { OAuthJourneyStore } from '@features/account/ports/oauthJourneyStore';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, recordFailure, sinceMs, startedAt } from '@features/account/shell/deps';
import { resumeJourney } from '@features/account/shell/journeys';
import { warn } from '@shared/log';
import {
  beginAuthLinkOpened,
  beginOauthReturned,
  endLinkOutcomeShown,
  endOauthFinished,
  endSessionEstablished,
} from '@shared/telemetry';
import { wallNow } from '@shared/timing';

async function signedInAfter(deps: AccountDeps): Promise<boolean> {
  try {
    const { session } = await deps.source.getSession();
    return session !== null;
  } catch (error) {
    warn('[account] the session after a failed link could not be read', error);
    return false;
  }
}

export async function openLink(
  deps: AccountDeps,
  store: OAuthJourneyStore,
  run: LinkRun,
): Promise<LinkOutcome> {
  const { telemetry } = deps;
  const opened = beginAuthLinkOpened(telemetry.journeyEnv);
  telemetry.record(opened.event);
  const returned = run.kind === 'oauth' ? beginOauthReturned(telemetry.journeyEnv) : null;
  if (returned !== null) telemetry.record(returned.event);
  const pending = run.kind === 'oauth' ? await store.take() : null;
  const verifyStartedAt = startedAt(telemetry);
  const outcome = await run.completer.complete(run.intent);
  const verifyMs = sinceMs(telemetry, verifyStartedAt);
  const resumed =
    pending === null
      ? null
      : resumeJourney(
          'oauth_started',
          telemetry.journeyEnv,
          pending.correlationId,
          wallNow() - pending.startedAtWallMs,
        );

  if (outcome === 'landed') {
    emit(
      telemetry,
      endLinkOutcomeShown(opened.journey, {
        outcome: run.kind === 'recovery' ? 'reset_form' : 'signed_in',
        signed_in_after: true,
        failure_shown: false,
        parse_link_ms: run.parseMs,
        verify_request_ms: verifyMs,
      }),
    );
    if (returned !== null) {
      emit(
        telemetry,
        endSessionEstablished(returned.journey, {
          parse_redirect_ms: run.parseMs,
          code_exchange_request_ms: verifyMs,
        }),
      );
    }
    if (resumed !== null) {
      emit(telemetry, endOauthFinished(resumed, { signed_in: true, cancelled: false }));
    }
    return outcome;
  }

  const text = linkFailureText(run.intent, outcome);
  recordFailure(telemetry, 'link', outcome === 'unreachable' ? 'network' : 'other', text);
  emit(
    telemetry,
    endLinkOutcomeShown(opened.journey, {
      outcome: 'failed',
      signed_in_after: await signedInAfter(deps),
      failure_shown: true,
      parse_link_ms: run.parseMs,
      verify_request_ms: verifyMs,
    }),
  );
  if (resumed !== null) {
    const cancelled = isCancelledLink(run.intent);
    emit(
      telemetry,
      endOauthFinished(resumed, {
        signed_in: false,
        cancelled,
        failure_cause: cancelled ? undefined : oauthFailureCause(run.intent, outcome),
      }),
    );
  }
  return outcome;
}
