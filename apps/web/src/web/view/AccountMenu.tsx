import { SignOutButton } from '@features/account';
import { SETTINGS_PATH } from '@features/settings';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { useEffect, useId, useRef, useState } from 'react';
import { TabLink } from '@/web/view/TabLink';
import type { NavTaps } from '@/web/view/useNavTaps';

interface AccountMenuProps {
  email: string | undefined;
  taps: NavTaps;
}

export function AccountMenu({ email, taps }: AccountMenuProps) {
  const [open, setOpen] = useState(false);
  const anchor = useRef<HTMLDivElement>(null);
  const menuId = useId();

  useEffect(() => {
    if (!open) return undefined;
    function onPointerDown(event: PointerEvent): void {
      if (event.target instanceof Node && anchor.current?.contains(event.target) === true) return;
      setOpen(false);
    }
    function onKeyDown(event: KeyboardEvent): void {
      if (event.key !== 'Escape') return;
      setOpen(false);
      anchor.current?.querySelector('button')?.focus();
    }
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  return (
    <div ref={anchor} className="menu-anchor account">
      <ActionButton
        action="app-shell.account-menu.open"
        className="icon-btn"
        aria-label={strings.app.account.menu.label}
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        onAct={() => {
          setOpen((was) => !was);
        }}
      >
        <Icon name="account" size={20} />
      </ActionButton>
      {open && (
        <div id={menuId} className="menu">
          {email !== undefined && <p className="menu-label">{email}</p>}
          <TabLink to={SETTINGS_PATH} taps={taps}>
            <Icon name="settings" size={18} />
            {strings.settings.screen.title}
          </TabLink>
          <hr />
          <SignOutButton />
        </div>
      )}
    </div>
  );
}
