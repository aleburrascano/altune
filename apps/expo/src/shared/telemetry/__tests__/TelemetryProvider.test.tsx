import type { PropsWithChildren } from 'react';
import { renderHook } from '@testing-library/react-native';

import { TelemetryProvider, useTelemetry, useUiTelemetry } from '@shared/telemetry';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { createTestTelemetry } from '@testing/test/services';

describe('useTelemetry', () => {
  it('returns the instance the provider was given', () => {
    const telemetry = createTestTelemetry();
    function wrapper({ children }: PropsWithChildren) {
      return <TelemetryProvider telemetry={telemetry}>{children}</TelemetryProvider>;
    }

    const { result } = renderHook(() => useTelemetry(), { wrapper });

    expect(result.current).toBe(telemetry);
    telemetry.dispose();
  });

  it('throws naming the missing provider when none is mounted', () => {
    expect(() => renderHook(() => useTelemetry())).toThrow('TelemetryProvider');
  });
});

describe('useUiTelemetry', () => {
  it('returns the instance the provider was given', () => {
    const telemetry = createTestTelemetry();
    function wrapper({ children }: PropsWithChildren) {
      return <TelemetryProvider telemetry={telemetry}>{children}</TelemetryProvider>;
    }

    const { result } = renderHook(() => useUiTelemetry(), { wrapper });

    expect(result.current.recordUserAction).toBe(telemetry.recordUserAction);
    telemetry.dispose();
  });

  it('records nothing and throws nothing when no provider is mounted', () => {
    const logs = recordLogs();
    const { result } = renderHook(() => useUiTelemetry());

    expect(() => {
      result.current.recordUserAction({ action: 'a.b', outcome: 'tapped' });
      result.current.recordFailureShown({ surface: 's', message: 'm' });
      result.current.reportClientError(new Error('x'), 'boundary');
    }).not.toThrow();
    expect(logs.warnings).toEqual([]);
  });
});
