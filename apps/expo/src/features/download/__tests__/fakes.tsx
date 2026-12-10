import type { PropsWithChildren, ReactElement } from 'react';
import { renderHook } from '@testing-library/react-native';

import { onSignOut, testTelemetry } from '@testing/test/services';
import { createAcquisition, type Acquisition } from '@features/download/core/acquisition/create';
import { AcquisitionProvider } from '@features/download/view/AcquisitionProvider';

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
