import { useDownloads } from '@features/download/view/DownloadsProvider';
import { strings } from '@generated/strings';
import { Notice } from '@shared/ui';

export function InterruptedNotice() {
  const { interrupted } = useDownloads();
  if (!interrupted) return null;
  return <Notice kind="warn">{strings.download.bar.interrupted.status}</Notice>;
}
