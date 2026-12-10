import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { StagingBanner } from '@/web/view/StagingBanner';

describe('StagingBanner', () => {
  it('warns on the staging host', () => {
    render(<StagingBanner hostname="staging.altune.app" />);

    expect(screen.getByRole('status')).toHaveTextContent(
      'Staging. Everything here is wiped every night. Use altune.app.',
    );
  });

  it.each(['altune.app', 'localhost', 'staging.altune.app.evil.example'])(
    'shows nothing on %s',
    (hostname) => {
      render(<StagingBanner hostname={hostname} />);

      expect(screen.queryByRole('status')).not.toBeInTheDocument();
    },
  );
});
