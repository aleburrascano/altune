import type { ShownDownload } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface DismissButtonProps {
  item: ShownDownload;
}

export function DismissButton({ item }: DismissButtonProps) {
  const service = useDownloadsService();
  return (
    <ActionButton
      action="acquisition.track.dismiss"
      className="link quiet"
      aria-label={trackWords(item.title).dismiss}
      onAct={() => {
        service.dismiss(item.trackId);
      }}
    >
      {strings.download.dismiss.action}
    </ActionButton>
  );
}
