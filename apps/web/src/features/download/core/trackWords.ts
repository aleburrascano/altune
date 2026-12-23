import { strings } from '@generated/strings';

export interface TrackWords {
  readonly title: string;
  readonly heading: string;
  readonly retry: string;
}

export function trackWords(title: string | null): TrackWords {
  if (title === null)
    return {
      title: strings.download.entry.untitled.title,
      heading: strings.download.bar.unnamed.title,
      retry: strings.download.retry.untitled.label,
    };
  return {
    title,
    heading: strings.download.bar.one.title({ title }),
    retry: strings.download.retry.label({ title }),
  };
}
