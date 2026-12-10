import type { FeaturedArtist } from '@shared/catalog/core/track/response';

export function featuredArtistsFromExtras(raw: unknown): FeaturedArtist[] {
  if (!Array.isArray(raw)) return [];
  const out: FeaturedArtist[] = [];
  const items: readonly unknown[] = raw;
  for (const item of items) {
    if (typeof item === 'string') {
      if (item.length > 0) out.push({ name: item, mbid: null, deezer_id: null });
      continue;
    }
    if (item !== null && typeof item === 'object') {
      const name = fieldOf(item, 'name');
      if (typeof name !== 'string' || name.length === 0) continue;
      const mbid = fieldOf(item, 'mbid');
      const deezerId = fieldOf(item, 'deezer_id');
      out.push({
        name,
        mbid: typeof mbid === 'string' ? mbid : null,
        deezer_id: typeof deezerId === 'number' && Number.isFinite(deezerId) ? deezerId : null,
      });
    }
  }
  return out;
}

function fieldOf(item: object, key: string): unknown {
  return key in item ? Reflect.get(item, key) : undefined;
}

export function withFeaturing(
  base: string,
  featured: readonly FeaturedArtist[] | undefined,
): string {
  if (!featured) return base;
  return [base, ...featured.map((f) => f.name)].join(', ');
}
