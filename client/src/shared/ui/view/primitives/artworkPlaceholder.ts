type PlaceholderSource = number | { uri: string };

function placeholderSourceOf(loaded: unknown): PlaceholderSource {
  if (typeof loaded === 'number') return loaded;
  if (typeof loaded === 'object' && loaded !== null) {
    const uri: unknown = Reflect.get(loaded, 'uri');
    if (typeof uri === 'string') return { uri };
  }
  throw new Error('the artwork placeholder did not load as an image source');
}

export const ARTWORK_PLACEHOLDER = placeholderSourceOf(require('@assets/artwork-placeholder.png'));
