import { useDownloads } from '@features/download/view/DownloadsProvider';
import { strings } from '@generated/strings';

export function MoreNotice() {
  const { items, hasUnshown } = useDownloads();
  if (!hasUnshown) return null;
  return <p className="muted">{strings.download.list.more.status({ count: items.length })}</p>;
}
