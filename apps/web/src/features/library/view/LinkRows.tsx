import { Link } from 'react-router-dom';
import { Thumb } from '@shared/ui';

interface LinkRowItem {
  readonly key: string;
  readonly to: string;
  readonly title: string;
  readonly line: string;
  readonly imageUrl: string | null;
}

interface LinkRowsProps {
  items: readonly LinkRowItem[];
  shape: 'round' | 'square';
}

export function LinkRows({ items, shape }: LinkRowsProps) {
  return (
    <ul className="result-list">
      {items.map((item) => (
        <li key={item.key} className="result-row link-row">
          <Thumb url={item.imageUrl} round={shape} />
          <div className="result-main">
            <Link to={item.to} className="result-title">
              {item.title}
            </Link>
            <span className="muted result-line">{item.line}</span>
          </div>
        </li>
      ))}
    </ul>
  );
}
