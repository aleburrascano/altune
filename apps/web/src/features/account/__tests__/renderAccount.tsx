import type { Telemetry } from '@shared/telemetry';
import { AccountTestBed } from '@testing/AccountTestBed';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { render } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactElement } from 'react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';

function Where() {
  const location = useLocation();
  return <p data-testid="where">{`${location.pathname}|${JSON.stringify(location.state)}`}</p>;
}

interface Entry {
  readonly pathname: string;
  readonly state: unknown;
}

export function renderAccount(
  fake: FakeAuthSource,
  screen: ReactElement,
  entry: string | Entry = '/screen',
  telemetry?: Telemetry,
) {
  render(
    <AccountTestBed source={fake.source} {...(telemetry === undefined ? null : { telemetry })}>
      <MemoryRouter initialEntries={[entry]}>
        <Routes>
          <Route path="/screen" element={screen} />
          <Route path="*" element={<Where />} />
        </Routes>
      </MemoryRouter>
    </AccountTestBed>,
  );
  return userEvent.setup();
}
