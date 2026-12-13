import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import type { ReactNode } from 'react';

const MARK_PX = 24;

type MarkTone = 'ok' | 'warn' | 'bad';

interface AuthDoneProps {
  tone: MarkTone;
  icon: IconName;
  title: string;
  children: ReactNode;
}

export function AuthDone({ tone, icon, title, children }: AuthDoneProps) {
  return (
    <div className="stack auth-head">
      <span className={`auth-mark ${tone}`}>
        <Icon name={icon} size={MARK_PX} />
      </span>
      <h1>{title}</h1>
      {children}
    </div>
  );
}
