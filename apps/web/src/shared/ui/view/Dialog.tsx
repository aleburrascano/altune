import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { ActionName } from '@shared/telemetry';
import { Notice } from '@shared/ui/view/Notices';
import type { DialogStart } from '@shared/ui/view/useDialogFocus';
import { useDialogFocus } from '@shared/ui/view/useDialogFocus';
import type { ReactNode, RefObject } from 'react';
import { useId, useRef } from 'react';

interface DialogProps {
  title: string;
  subtitle?: string;
  wide?: boolean;
  startsOn?: DialogStart;
  panelRef?: RefObject<HTMLDivElement>;
  onClose: () => void;
  children: ReactNode;
}

export function Dialog({
  title,
  subtitle,
  wide = false,
  startsOn = 'first-control',
  panelRef,
  onClose,
  children,
}: DialogProps) {
  const titleId = useId();
  const ownPanel = useRef<HTMLDivElement>(null);
  const panel = panelRef ?? ownPanel;
  useDialogFocus(panel, startsOn, onClose);
  return (
    <div className="dialog-backdrop">
      <div
        ref={panel}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        className={wide ? 'dialog wide' : 'dialog'}
      >
        <div className="dialog-head">
          <div>
            <h2 id={titleId} className="section-title">
              {title}
            </h2>
            {subtitle !== undefined && <p className="muted wrap">{subtitle}</p>}
          </div>
        </div>
        {children}
      </div>
    </div>
  );
}

interface ConfirmDialogProps {
  title: string;
  message: string;
  confirmLabel: string;
  busy: boolean;
  failure: string | null;
  confirmAction: ActionName;
  cancelAction: ActionName;
  onConfirm: () => void;
  onClose: () => void;
}

export function ConfirmDialog({
  title,
  message,
  confirmLabel,
  busy,
  failure,
  confirmAction,
  cancelAction,
  onConfirm,
  onClose,
}: ConfirmDialogProps) {
  return (
    <Dialog title={title} onClose={onClose}>
      <p className="wrap">{message}</p>
      {failure !== null && <Notice kind="bad">{failure}</Notice>}
      <div className="dialog-actions">
        <ActionButton action={cancelAction} className="btn btn-quiet" onAct={onClose}>
          {strings.common.cancel.action}
        </ActionButton>
        <ActionButton
          action={confirmAction}
          className="btn btn-danger-solid"
          disabled={busy}
          onAct={onConfirm}
        >
          {busy ? strings.common.working.status : confirmLabel}
        </ActionButton>
      </div>
    </Dialog>
  );
}
