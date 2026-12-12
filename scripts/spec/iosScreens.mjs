const DIRECT_CALL = /\.screenView\(\s*\.(\w+)\s*\)/g;
const PASSED_PROPERTY = /\.screenView\(\s*(?!\.)(?:\w+\.)*(\w+)\s*\)/g;
const SCREEN_PROPERTY = /var (\w+):\s*Screen\s*\{([\s\S]*?)\n {4}\}/g;
const SCREEN_CASE = /:\s*\.(\w+)\s*$/gm;

export function namedScreens(texts) {
  const named = new Map();
  const note = (name, path) => named.set(name, [...(named.get(name) ?? []), path]);
  const passed = new Set(
    texts.flatMap(({ text }) => Array.from(text.matchAll(PASSED_PROPERTY), (call) => call[1])),
  );
  for (const { path, text } of texts) {
    for (const call of text.matchAll(DIRECT_CALL)) note(call[1], path);
    for (const property of text.matchAll(SCREEN_PROPERTY)) {
      if (!passed.has(property[1])) continue;
      for (const row of property[2].matchAll(SCREEN_CASE)) note(row[1], path);
    }
  }
  return named;
}
