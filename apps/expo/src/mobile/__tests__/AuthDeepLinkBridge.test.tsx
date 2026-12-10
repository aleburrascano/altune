import { render } from '@testing-library/react-native';

import type { AuthIntents, LinkEvents } from '@features/account';
import { AuthDeepLinkBridge } from '@/mobile/wiring/AuthDeepLinkBridge';
import { flushPromises } from '@testing/flushPromises';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { recordDialogs } from '@testing/recordDialogs';
import { TestServices } from '@testing/test/services';

const COLD_START_LINK = 'altune://auth/callback?code=spent-once';
const RERENDERS = 3;

interface Counted {
  links: LinkEvents;
  intents: AuthIntents;
  initialUrlReads: jest.Mock;
  completions: jest.Mock;
}

function countedBridgeInputs(): Counted {
  const initialUrlReads = jest.fn().mockResolvedValue(COLD_START_LINK);
  const completions = jest
    .fn()
    .mockResolvedValueOnce({ kind: 'success' })
    .mockResolvedValue({ kind: 'failure', cause: 'spent', error: new Error('spent') });
  return {
    links: { initialUrl: initialUrlReads, subscribeUrl: () => () => undefined },
    intents: { complete: completions },
    initialUrlReads,
    completions,
  };
}

describe('AuthDeepLinkBridge', () => {
  it('reads the cold-start link once and completes it once, however often its parent re-renders', async () => {
    const { links, intents, initialUrlReads, completions } = countedBridgeInputs();
    recordLogs();
    const alerts = recordDialogs();
    function tree() {
      return (
        <TestServices dialogs={alerts}>
          <AuthDeepLinkBridge links={links} intents={intents} />
        </TestServices>
      );
    }
    const view = render(tree());
    await flushPromises();

    for (let i = 0; i < RERENDERS; i += 1) {
      view.rerender(tree());
      await flushPromises();
    }

    expect(initialUrlReads).toHaveBeenCalledTimes(1);
    expect(completions).toHaveBeenCalledTimes(1);
    expect(alerts.alerts).toEqual([]);
  });
});
