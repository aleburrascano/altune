import { strings } from '@generated/strings';
import { Icon } from '@shared/icons';
import { Thumb } from '@shared/ui';
import type { ReactNode } from 'react';
import { useEffect } from 'react';
import { Link } from 'react-router-dom';

const BACK_ICON_PX = 18;

interface DetailHeaderProps {
  title: string;
  line: string;
  imageUrl: string | null;
  shape: 'round' | 'square';
  backTo: string;
  children: ReactNode;
}

export function DetailHeader({
  title,
  line,
  imageUrl,
  shape,
  backTo,
  children,
}: DetailHeaderProps) {
  useEffect(() => {
    document.title = strings.library.document.title({ title });
  }, [title]);

  return (
    <header className="sx-head">
      <Link to={backTo} className="back">
        <Icon name="chevronDown" size={BACK_ICON_PX} />
        {strings.search.detail.back.action}
      </Link>
      <div className="detail sx-detail">
        <Thumb url={imageUrl} label={title} size="head" hero round={shape} />
        <div className="detail-body">
          <h1>{title}</h1>
          <p className="meta">{line}</p>
          {children}
        </div>
      </div>
    </header>
  );
}
