import { useAction } from '@shared/actions/view/useAction';
import type { ActionName } from '@shared/telemetry';
import type { ComponentProps } from 'react';
import { Link, NavLink } from 'react-router-dom';

type LinkProps = Omit<ComponentProps<typeof Link>, 'onClick'>;
type NavLinkProps = Omit<ComponentProps<typeof NavLink>, 'onClick'>;

interface ActionLinkProps extends LinkProps {
  readonly action: ActionName;
}

interface ActionNavLinkProps extends NavLinkProps {
  readonly action: ActionName;
}

export function ActionLink({ action, ...native }: ActionLinkProps) {
  const perform = useAction();
  return (
    <Link
      {...native}
      onClick={() => {
        perform(action);
      }}
    />
  );
}

export function ActionNavLink({ action, ...native }: ActionNavLinkProps) {
  const perform = useAction();
  return (
    <NavLink
      {...native}
      onClick={() => {
        perform(action);
      }}
    />
  );
}
