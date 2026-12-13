import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import { initials } from '@shared/ui/core/initials';

export type ThumbSize = 'list' | 'head' | 'cover' | 'fill';

interface ThumbProps {
  url: string | null;
  round: 'round' | 'square';
  large?: boolean;
  hero?: boolean;
  placeholder?: IconName;
  label?: string;
  size?: ThumbSize;
}

const PLACEHOLDER_ICON_PX = 24;
const SIZES_WITH_SLEEVE: readonly ThumbSize[] = ['head', 'cover', 'fill'];

function placeholderOf(round: ThumbProps['round'], chosen: IconName | undefined): IconName {
  if (chosen !== undefined) return chosen;
  return round === 'round' ? 'artist' : 'album';
}

export function Thumb({
  url,
  round,
  large = false,
  hero = false,
  placeholder,
  label,
  size,
}: ThumbProps) {
  const classes = ['thumb', 'art'];
  if (round === 'round') classes.push('thumb-round', 'round');
  if (large) classes.push('np-cover');
  if ((large || hero) && url === null) classes.push('thumb-hero');
  if (size !== undefined) classes.push(`thumb-${size}`);
  if (size === 'fill') classes.push('fill');
  const sleeve = label !== undefined && size !== undefined && SIZES_WITH_SLEEVE.includes(size);
  return (
    <div className={classes.join(' ')} aria-hidden="true">
      {url !== null && <img src={url} alt="" loading="lazy" className="thumb-image" />}
      {url === null && sleeve && (
        <span className="sleeve">{round === 'round' ? initials(label) : label}</span>
      )}
      {url === null && !sleeve && (
        <Icon name={placeholderOf(round, placeholder)} size={PLACEHOLDER_ICON_PX} />
      )}
    </div>
  );
}
