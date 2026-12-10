import { renderHook } from '@testing-library/react-native';

import { makeIdlePlayback } from '@testing/factories';
import { withNativePlayback } from '@features/playback/__tests__/fakes';
import { useQueuePlayback } from '@features/playback/view/queue/usePlayerQueue';

const POSITION_TICK_MS = 500;

describe('useQueuePlayback identity', () => {
  it('keeps the same controls while only the playback position changes', () => {
    const transport = makeIdlePlayback();
    const { result, rerender } = renderHook(
      (current: ReturnType<typeof makeIdlePlayback>) => useQueuePlayback(current),
      { initialProps: transport, wrapper: withNativePlayback },
    );
    const first = result.current;

    rerender({ ...transport, positionMs: transport.positionMs + POSITION_TICK_MS });

    expect(result.current).toBe(first);
  });
});
