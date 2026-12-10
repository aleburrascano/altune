import { testTelemetry } from '@testing/test/services';
import { warmUpFirstRender } from '@testing/warmUpFirstRender';

let sessionIdDuringWarmUp = '';

warmUpFirstRender(async () => {
  sessionIdDuringWarmUp = testTelemetry.getSessionId();
});

describe('warmUpFirstRender', () => {
  it('lets the warm-up read telemetry before any test has installed one', () => {
    expect(sessionIdDuringWarmUp).not.toBe('');
  });
});
