import { AuthProvider } from '@shared/auth';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { render } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactElement } from 'react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';

function Where() {
  const location = useLocation();
  return <p data-testid="where">{`${location.pathname}|${JSON.stringify(location.state)}`}</p>;
}

export function renderAccount(
  fake: FakeAuthSource,
  screen: ReactElement,
  entry: string = '/screen',
) {
  render(
    <AuthProvider source={fake.source}>
      <MemoryRouter initialEntries={[entry]}>
        <Routes>
          <Route path="/screen" element={screen} />
          <Route path="*" element={<Where />} />
        </Routes>
      </MemoryRouter>
    </AuthProvider>,
  );
  return userEvent.setup();
}
