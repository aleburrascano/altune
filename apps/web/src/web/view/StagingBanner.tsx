import { strings } from '@generated/strings';
import { Icon } from '@shared/icons';

const STAGING_HOST = 'staging.altune.app';
const NOTICE_ICON_PX = 18;

function isStagingHost(hostname: string): boolean {
  return hostname.toLowerCase() === STAGING_HOST;
}

interface StagingBannerProps {
  hostname: string;
}

export function StagingBanner({ hostname }: StagingBannerProps) {
  if (!isStagingHost(hostname)) return null;
  return (
    <div role="status" className="notice warn staging-banner">
      <Icon name="errorCircle" size={NOTICE_ICON_PX} />
      <div className="notice-body">
        <span>{strings.app.staging.notice.body}</span>
      </div>
    </div>
  );
}
