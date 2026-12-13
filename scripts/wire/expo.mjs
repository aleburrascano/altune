import { isGeneratedPath, isTestPath, loadProgram, walk } from './program.mjs';

const WIRE_FILE = /(^|\/)wire\.generated\.ts$/;

export function expoStatuses(root, schemaProps) {
  const { ts, checker, files } = loadProgram(root, 'expo');
  const wire = files.find(({ rel }) => WIRE_FILE.test(rel));
  if (!wire) throw new Error('apps/expo has no wire.generated.ts in its TypeScript program');

  const declared = new Map();
  walk(ts, wire.file, (node) => {
    if (!ts.isPropertySignature(node) || !ts.isTypeLiteralNode(node.parent)) return;
    const schema = node.parent.parent;
    const holder = schema?.parent?.parent;
    if (!schema || !ts.isPropertySignature(schema) || !holder || !ts.isPropertySignature(holder))
      return;
    if (holder.name.getText() !== 'schemas') return;
    declared.set(
      node,
      `${schema.name.getText().replaceAll(/['"]/g, '')}.${node.name.getText().replaceAll(/['"]/g, '')}`,
    );
  });

  const read = new Set();
  const sources = files.filter(
    ({ rel }) => rel.startsWith('src/') && !isTestPath(rel) && !isGeneratedPath(rel),
  );
  for (const { file } of sources) {
    walk(ts, file, (node) => {
      if (!ts.isIdentifier(node) && !ts.isStringLiteral(node)) return;
      for (const declaration of checker.getSymbolAtLocation(node)?.declarations ?? []) {
        if (declared.has(declaration)) read.add(declaration);
      }
    });
  }

  const status = new Map();
  for (const [declaration, key] of declared) {
    const [schema, field] = key.split('.');
    if (schemaProps.get(schema)?.has(field))
      status.set(key, read.has(declaration) ? 'used' : 'unused');
  }
  return { status };
}
