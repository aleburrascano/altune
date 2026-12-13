import { Cover } from '@features/library/view/Cover';
import type { IconName } from '@shared/icons';
import { Link } from 'react-router-dom';

interface LinkCardItem {
  readonly key: string;
  readonly to: string;
  readonly title: string;
  readonly line: string;
  readonly imageUrls: readonly string[];
}

interface LinkCardsProps {
  items: readonly LinkCardItem[];
  shape: 'round' | 'square';
  icon: IconName;
}

export function LinkCards({ items, shape, icon }: LinkCardsProps) {
  return (
    <ul className="cards">
      {items.map((item) => (
        <li key={item.key} className="cards-item">
          <div className={shape === 'round' ? 'card center' : 'card'}>
            <Cover
              imageUrls={item.imageUrls}
              label={item.title}
              shape={shape}
              icon={icon}
              size="fill"
            />
            <div>
              <Link to={item.to} className="name card-link block ellipsis">
                {item.title}
              </Link>
              <span className="sub num">{item.line}</span>
            </div>
          </div>
        </li>
      ))}
    </ul>
  );
}
