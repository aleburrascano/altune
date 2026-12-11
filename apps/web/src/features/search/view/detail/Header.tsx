import { strings } from '@generated/strings';
import { useEffect } from 'react';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { Thumb } from '@shared/ui';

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
    <header className="grid gap-4">
      <Link to={backTo} className="back-link">
        {strings.search.detail.back.action}
      </Link>
      <div className="detail-header">
        <Thumb url={imageUrl} round={shape} />
        <div className="grid gap-1">
          <h1>{title}</h1>
          <p className="muted">{line}</p>
        </div>
      </div>
      {children}
    </header>
  );
}
