import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';

const ICON_PX = 18;

export type OwnTone = 'plain' | 'ok' | 'busy' | 'bad';

interface OwnLineProps {
  icon: IconName;
  tone: OwnTone;
  text: string;
}

export function OwnLine({ icon, tone, text }: OwnLineProps) {
  return (
    <p role="status" className={`sx-own ${tone}`}>
      <Icon name={icon} size={ICON_PX} />
      <span>{text}</span>
    </p>
  );
}
