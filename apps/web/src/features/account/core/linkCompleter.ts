import type { AuthSource, LinkReply } from '@shared/auth';
import { warn } from '@shared/log';
import { credentialKeyOf } from '@features/account/core/authLink';
import type { LinkIntent } from '@features/account/core/authLink';

export type LinkOutcome = 'landed' | 'refused' | 'unreachable';

export interface LinkCompleter {
  complete(intent: LinkIntent): Promise<LinkOutcome>;
}

interface Consumption {
  readonly credential: string;
  readonly outcome: Promise<LinkOutcome>;
}

function outcomeOfReply(reply: LinkReply): LinkOutcome {
  if (reply.ok) return 'landed';
  return reply.reason === 'network' ? 'unreachable' : 'refused';
}

async function refusalWhileSignedIn(source: AuthSource): Promise<LinkOutcome | null> {
  const { session, error } = await source.getSession();
  if (session !== null) return 'refused';
  if (error !== null) return error.name === 'AuthRetryableFetchError' ? 'unreachable' : 'refused';
  return null;
}

async function spend(source: AuthSource, intent: LinkIntent): Promise<LinkOutcome> {
  switch (intent.kind) {
    case 'invalid':
      warn('[account] a link carried nothing to spend', intent.cause);
      return 'refused';
    case 'refused':
      warn('[account] the server refused the link', intent.errorCode);
      return 'refused';
    case 'code': {
      const refusal = intent.flow === 'oauth' ? null : await refusalWhileSignedIn(source);
      if (refusal !== null) return refusal;
      return outcomeOfReply(await source.exchangeCode(intent.code));
    }
    case 'hash': {
      const refusal = await refusalWhileSignedIn(source);
      if (refusal !== null) return refusal;
      return outcomeOfReply(
        await source.verifyLink({ type: intent.type, tokenHash: intent.tokenHash }),
      );
    }
  }
}

async function spendSafely(source: AuthSource, intent: LinkIntent): Promise<LinkOutcome> {
  try {
    return await spend(source, intent);
  } catch (error) {
    warn('[account] spending a link threw', error);
    return 'refused';
  }
}

export function createLinkCompleter(source: AuthSource): LinkCompleter {
  let active: Consumption | null = null;

  async function claim(credential: string, intent: LinkIntent): Promise<LinkOutcome> {
    const consumption: Consumption = { credential, outcome: spendSafely(source, intent) };
    active = consumption;
    const outcome = await consumption.outcome;
    if (outcome !== 'landed' && active === consumption) active = null;
    return outcome;
  }

  return {
    complete(intent) {
      const credential = credentialKeyOf(intent);
      if (credential === null) return spendSafely(source, intent);
      if (active?.credential === credential) return active.outcome;
      return claim(credential, intent);
    },
  };
}
