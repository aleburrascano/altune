import type { PropsWithChildren, ReactElement } from 'react';
import { renderHook } from '@testing-library/react-native';

import { onSignOut, testTelemetry } from '@testing/testServices';
import { createAcquisition, type Acquisition } from '@features/acquisition/core/acquisition';
import { AcquisitionProvider } from '@features/acquisition/view/AcquisitionProvider';

export function freshAcquisition(): Acquisition {
  return createAcquisition({ onSignOut, telemetry: testTelemetry });
}

export function acquisitionWrapper(acquisition: Acquisition) {
  return function Wrapper({ children }: PropsWithChildren): ReactElement {
    return <AcquisitionProvider acquisition={acquisition}>{children}</AcquisitionProvider>;
  };
}

export function renderWithAcquisition<T>(acquisition: Acquisition, hook: () => T) {
  return renderHook(hook, { wrapper: acquisitionWrapper(acquisition) });
}
