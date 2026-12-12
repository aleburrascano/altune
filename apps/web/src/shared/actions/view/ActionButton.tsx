import type { PerformAction } from '@shared/actions/view/usePerformAction';
import { usePerformAction } from '@shared/actions/view/usePerformAction';
import type { ActionName } from '@shared/telemetry';
import type { ButtonHTMLAttributes } from 'react';

type NativeButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'onClick' | 'type'>;

interface CountedProps extends NativeButtonProps {
  readonly action: ActionName;
  readonly onAct: () => void;
  readonly onGuardedAct?: undefined;
}

interface GuardedProps extends NativeButtonProps {
  readonly action: ActionName;
  readonly onGuardedAct: () => void;
  readonly onAct?: undefined;
}

type ActionButtonProps = CountedProps | GuardedProps;

export function ActionButton({ action, onAct, onGuardedAct, ...native }: ActionButtonProps) {
  const perform: PerformAction = usePerformAction();
  return (
    <button
      {...native}
      type="button"
      onClick={() => {
        if (onGuardedAct !== undefined) {
          onGuardedAct();
          return;
        }
        perform(action);
        onAct();
      }}
    />
  );
}

type SubmitButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'onClick' | 'type'>;

export function SubmitButton(props: SubmitButtonProps) {
  return <button {...props} type="submit" />;
}
