import { TelemetryProvider } from '@shared/telemetry';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link, MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { useScreenViews } from '@/web/view/useScreenViews';

const PLACES = [
  ['Home', '/', 'home'],
  ['Track', '/track/deezer/100?q=secret+words', 'track'],
  ['Unreleased', '/artist/deezer/300/unreleased', 'artist_unreleased'],
  ['Playlist', '/library/playlists/abc', 'library_playlist'],
  ['Featuring', '/library/featuring?name=private', 'library_featuring'],
  ['Settings', '/settings', 'settings'],
  ['Nowhere', '/nothing/here', 'not_found'],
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
  it('records each screen once, by its catalog name and never its address', async () => {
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

    expect(screenViews).toEqual(['search', ...PLACES.map(([, , screenName]) => screenName)]);
  });

  it('leaves the player, queue and options to the player, which records them as they open', () => {
    for (const address of ['/player', '/player/queue', '/player/options']) {
      const { telemetry, screenViews } = recordingTelemetry();
      render(
        <TelemetryProvider telemetry={telemetry}>
          <MemoryRouter initialEntries={[address]}>
            <Probe />
          </MemoryRouter>
        </TelemetryProvider>,
      );

      expect(screenViews).toEqual([]);
      cleanup();
    }
  });
});
