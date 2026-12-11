import type { IconName } from '@generated/icons';
import { ICON_SHAPES } from '@generated/icons';
import { createElement } from 'react';

export type { IconName };

const DEFAULT_SIZE_PX = 24;

interface IconProps {
  name: IconName;
  size?: number;
}

export function Icon({ name, size = DEFAULT_SIZE_PX }: IconProps) {
  return (
    <svg
      className="icon"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      {ICON_SHAPES[name].map((shape, index) =>
        createElement(shape.tag, { key: `${shape.tag}-${String(index)}`, ...shape.attrs }),
      )}
    </svg>
  );
}
