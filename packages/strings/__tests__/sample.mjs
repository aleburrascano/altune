import { parseSource } from '../src/source.mjs';

export function entriesOf(value) {
  return parseSource([{ area: 'library', text: JSON.stringify(value) }]);
}

export const SAMPLE = entriesOf({
  'library.delete.action': 'Delete',
  'library.delete.confirm.title': {
    text: 'Delete {title} from your library?',
    args: { title: 'string' },
  },
  'library.tracks.count': { one: '{count} song', other: '{count} songs', args: { count: 'int' } },
  'library.backfill.status': {
    text: 'Updated {updated} of {scanned} songs.',
    args: { updated: 'int', scanned: 'int' },
  },
  'library.quote.body': { text: 'Couldn\'t say "hi" \\ `x`', platforms: ['web'], why: 'web only' },
  'library.tick.title': { text: 'Use `{name}` \\ "{name}"', args: { name: 'string' } },
  'library.lyrics.hint': { text: 'Seeks to this line', platforms: ['ios'], why: 'VoiceOver only' },
});
