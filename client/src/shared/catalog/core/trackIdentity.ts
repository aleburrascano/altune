const IDENTITY_FOLD_LOCALE = 'en-US';

export function trackIdentityKey(title: string, artist: string): string | null {
  const foldedTitle = title.trim().toLocaleLowerCase(IDENTITY_FOLD_LOCALE);
  const foldedArtist = artist.trim().toLocaleLowerCase(IDENTITY_FOLD_LOCALE);
  if (foldedTitle.length === 0 || foldedArtist.length === 0) return null;
  return `${foldedTitle.length}:${foldedTitle}:${foldedArtist}`;
}
