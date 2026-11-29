import type { PropsWithChildren, ReactElement } from 'react';
import { renderHook } from '@testing-library/react-native';

import { onSignOut } from '@shared/session';
import { httpAcquisitionPort } from '@features/acquisition/adapters/http/acquisitionHttp';
import { createAcquisition, type Acquisition } from '@features/acquisition/core/acquisition';
import type { AcquisitionPort } from '@features/acquisition/ports/ports';
import { AcquisitionProvider } from '@features/acquisition/view/AcquisitionProvider';

export function freshAcquisition(): Acquisition {
  return createAcquisition({ onSignOut });
}

export function acquisitionWrapper(
  acquisition: Acquisition,
  port: AcquisitionPort = httpAcquisitionPort,
) {
  return function Wrapper({ children }: PropsWithChildren): ReactElement {
    return (
      <AcquisitionProvider port={port} acquisition={acquisition}>
        {children}
      </AcquisitionProvider>
    );
  };
}

export function renderWithAcquisition<T>(
  acquisition: Acquisition,
  hook: () => T,
  port?: AcquisitionPort,
) {
  return renderHook(hook, { wrapper: acquisitionWrapper(acquisition, port) });
}
