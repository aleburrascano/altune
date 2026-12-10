const STAGING_HOST = 'staging.altune.app';
const STAGING_BANNER_COPY = 'Staging. Everything here is wiped every night. Use altune.app.';

function isStagingHost(hostname: string): boolean {
  return hostname.toLowerCase() === STAGING_HOST;
}

interface StagingBannerProps {
  hostname: string;
}

export function StagingBanner({ hostname }: StagingBannerProps) {
  if (!isStagingHost(hostname)) return null;
  return (
    <p role="status" className="muted text-center p-2">
      {STAGING_BANNER_COPY}
    </p>
  );
}
