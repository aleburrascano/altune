import { Icon } from '@shared/icons';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';

interface BackLinkProps {
  to: string;
  children: ReactNode;
}

export function BackLink({ to, children }: BackLinkProps) {
  return (
    <Link to={to} className="back-link">
      <Icon name="chevronDown" size={18} />
      {children}
    </Link>
  );
}
