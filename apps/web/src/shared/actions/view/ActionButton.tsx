import type { PerformAction } from '@shared/actions/view/useAction';
import { useAction } from '@shared/actions/view/useAction';
import type { ActionName } from '@shared/telemetry';
import type { ButtonHTMLAttributes } from 'react';

type NativeButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'onClick' | 'type'>;

interface ActionButtonProps extends NativeButtonProps {
  readonly action: ActionName;
  readonly onAct: () => void;
}

export function ActionButton({ action, onAct, ...native }: ActionButtonProps) {
  const perform: PerformAction = useAction();
  return (
    <button
      {...native}
      type="button"
      onClick={() => {
        perform(action);
        onAct();
      }}
    />
  );
}
