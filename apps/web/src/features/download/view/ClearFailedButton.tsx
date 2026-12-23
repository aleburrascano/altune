import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface ClearFailedButtonProps {
  focusHome: () => void;
}

export function ClearFailedButton({ focusHome }: ClearFailedButtonProps) {
  const service = useDownloadsService();
  const button = useFocusHome<HTMLDivElement>(focusHome);
  return (
    <div ref={button}>
      <ActionButton
        action="acquisition.list.clear-failed"
        className="btn"
        onAct={() => {
          service.clearFailed();
        }}
      >
        {strings.download.list.clearFailed.action}
      </ActionButton>
    </div>
  );
}
