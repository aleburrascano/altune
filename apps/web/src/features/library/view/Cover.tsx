import type { IconName } from '@shared/icons';
import type { ThumbSize } from '@shared/ui';
import { Thumb } from '@shared/ui';

const MOSAIC_TILES = 4;

interface CoverProps {
  imageUrls: readonly string[];
  label: string;
  shape: 'round' | 'square';
  icon: IconName;
  size: ThumbSize;
}

export function Cover({ imageUrls, label, shape, icon, size }: CoverProps) {
  const tiles = imageUrls.slice(0, MOSAIC_TILES);
  if (tiles.length === MOSAIC_TILES) {
    return (
      <div className={`thumb art thumb-${size} mosaic`} aria-hidden="true">
        {tiles.map((url, index) => (
          <img key={`${String(index)}-${url}`} src={url} alt="" loading="lazy" />
        ))}
      </div>
    );
  }
  return (
    <Thumb url={imageUrls[0] ?? null} round={shape} size={size} label={label} placeholder={icon} />
  );
}
