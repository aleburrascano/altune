import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';

interface ThumbProps {
  url: string | null;
  round: 'round' | 'square';
  large?: boolean;
  placeholder?: IconName;
}

const PLACEHOLDER_ICON_PX = 24;

function placeholderOf(round: ThumbProps['round'], chosen: IconName | undefined): IconName {
  if (chosen !== undefined) return chosen;
  return round === 'round' ? 'artist' : 'album';
}

export function Thumb({ url, round, large = false, placeholder }: ThumbProps) {
  const classes = ['thumb'];
  if (round === 'round') classes.push('thumb-round');
  if (large) classes.push('np-cover');
  if (large && url === null) classes.push('thumb-hero');
  return (
    <div className={classes.join(' ')} aria-hidden="true">
      {url === null ? (
        <Icon name={placeholderOf(round, placeholder)} size={PLACEHOLDER_ICON_PX} />
      ) : (
        <img src={url} alt="" loading="lazy" className="thumb-image" />
      )}
    </div>
  );
}
