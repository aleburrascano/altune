import { ActionButton, usePerformAction } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import type { ActionName } from '@shared/telemetry';
import type { ReactNode, RefObject } from 'react';
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

const GAP_PX = 4;
const ICON_PX = 18;
const ITEM_SELECTOR = 'button:not([disabled]), a[href]';

interface MenuProps {
  label: string;
  action: ActionName;
  heading?: string;
  compact?: boolean;
  children: (close: () => void) => ReactNode;
}

function itemsOf(menu: HTMLElement): HTMLElement[] {
  return Array.from(menu.querySelectorAll<HTMLElement>(ITEM_SELECTOR));
}

function triggerOf(anchor: RefObject<HTMLElement>): HTMLElement | null {
  return anchor.current?.querySelector('button') ?? null;
}

function placeBeside(trigger: HTMLElement, menu: HTMLElement): void {
  const box = trigger.getBoundingClientRect();
  const below = box.bottom + GAP_PX;
  const above = box.top - GAP_PX - menu.offsetHeight;
  const fitsBelow = below + menu.offsetHeight <= window.innerHeight;
  const wanted = fitsBelow || above < 0 ? below : above;
  const lowest = window.innerHeight - menu.offsetHeight - GAP_PX;
  menu.style.top = `${String(Math.max(GAP_PX, Math.min(wanted, lowest)))}px`;
  menu.style.maxHeight = `${String(window.innerHeight - GAP_PX - GAP_PX)}px`;
  const left = Math.min(
    box.right - menu.offsetWidth,
    window.innerWidth - menu.offsetWidth - GAP_PX,
  );
  menu.style.left = `${String(Math.max(GAP_PX, left))}px`;
}

function stepFocus(menu: HTMLElement, step: 1 | -1): void {
  const items = itemsOf(menu);
  const active = document.activeElement;
  const at = active instanceof HTMLElement ? items.indexOf(active) : -1;
  items[(at + step + items.length) % items.length]?.focus();
}

export function Menu({ label, action, heading, compact = false, children }: MenuProps) {
  const [open, setOpen] = useState(false);
  const anchor = useRef<HTMLSpanElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const menuId = useId();
  const perform = usePerformAction();

  function close(): void {
    setOpen(false);
    triggerOf(anchor)?.focus();
  }

  useLayoutEffect(() => {
    const trigger = triggerOf(anchor);
    const panel = menu.current;
    if (!open || trigger === null || panel === null) return;
    placeBeside(trigger, panel);
    itemsOf(panel)[0]?.focus({ preventScroll: true });
  }, [open]);

  useEffect(() => {
    if (!open) return undefined;
    function leave(): void {
      setOpen(false);
    }
    function onScroll(event: Event): void {
      const target = event.target;
      if (target instanceof Node && menu.current?.contains(target) === true) return;
      leave();
    }
    function onPointerDown(event: PointerEvent): void {
      const target = event.target;
      if (!(target instanceof Node)) return;
      if (menu.current?.contains(target) === true || anchor.current?.contains(target) === true) {
        return;
      }
      leave();
    }
    function onKeyDown(event: KeyboardEvent): void {
      const panel = menu.current;
      if (panel === null) return;
      if (event.key === 'Escape') {
        event.stopPropagation();
        leave();
        triggerOf(anchor)?.focus();
      } else if (event.key === 'Tab') {
        leave();
        triggerOf(anchor)?.focus();
      } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault();
        stepFocus(panel, event.key === 'ArrowDown' ? 1 : -1);
      }
    }
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    window.addEventListener('scroll', onScroll, true);
    window.addEventListener('resize', leave);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
      window.removeEventListener('scroll', onScroll, true);
      window.removeEventListener('resize', leave);
    };
  }, [open]);

  return (
    <span ref={anchor} className="menu-anchor">
      <ActionButton
        action={action}
        className={compact ? 'icon-btn sm' : 'icon-btn'}
        aria-label={label}
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        onGuardedAct={() => {
          if (!open) perform(action);
          setOpen(!open);
        }}
      >
        <Icon name="more" size={ICON_PX} />
      </ActionButton>
      {open &&
        createPortal(
          <div ref={menu} id={menuId} className="menu floating">
            {heading !== undefined && <p className="menu-label ellipsis">{heading}</p>}
            {children(close)}
          </div>,
          document.body,
        )}
    </span>
  );
}

interface MenuItemBase {
  action: ActionName;
  icon: IconName;
  danger?: boolean;
  disabled?: boolean;
  children: ReactNode;
}

interface CountedMenuItem extends MenuItemBase {
  onAct: () => void;
  onGuardedAct?: undefined;
}

interface GuardedMenuItem extends MenuItemBase {
  onGuardedAct: () => void;
  onAct?: undefined;
}

export function MenuItem(props: CountedMenuItem | GuardedMenuItem) {
  const { action, icon, danger = false, disabled = false, children } = props;
  const className = danger ? 'danger' : undefined;
  const body = (
    <>
      <Icon name={icon} size={ICON_PX} />
      {children}
    </>
  );
  if (props.onGuardedAct !== undefined) {
    return (
      <ActionButton
        action={action}
        className={className}
        disabled={disabled}
        onGuardedAct={props.onGuardedAct}
      >
        {body}
      </ActionButton>
    );
  }
  return (
    <ActionButton action={action} className={className} disabled={disabled} onAct={props.onAct}>
      {body}
    </ActionButton>
  );
}
