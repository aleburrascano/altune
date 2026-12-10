import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link, MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { TelemetryProvider } from '@shared/telemetry';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { useScreenViews } from '@/web/view/useScreenViews';

const PLACES = [
  ['Home', '/', '/'],
  ['Track', '/track/deezer/100?q=secret+words', '/track/:provider/:externalId'],
  ['Unreleased', '/artist/deezer/300/unreleased', '/artist/:provider/:externalId/unreleased'],
  ['Playlist', '/library/playlists/abc', '/library/playlists/:playlistId'],
  ['Settings', '/settings', '/settings'],
  ['Nowhere', '/nothing/here', '*'],
] as const;

function Probe() {
  useScreenViews();
  return (
    <nav>
      {PLACES.map(([name, address]) => (
        <Link key={name} to={address}>
          {name}
        </Link>
      ))}
    </nav>
  );
}

describe('screen views', () => {
  it('records each screen once, by its route pattern and never its address', async () => {
    const { telemetry, screenViews } = recordingTelemetry();
    const user = userEvent.setup();
    render(
      <TelemetryProvider telemetry={telemetry}>
        <MemoryRouter initialEntries={['/search?q=private']}>
          <Probe />
        </MemoryRouter>
      </TelemetryProvider>,
    );

    for (const [name] of PLACES) await user.click(screen.getByRole('link', { name }));

    expect(screenViews).toEqual(['/search', ...PLACES.map(([, , pattern]) => pattern)]);
  });
});
