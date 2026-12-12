export const FIELDS_GO = 'apps/api/shared/eventfields/specs.generated.go';

const KIND_NAMES = {
  boolean: 'kindBoolean',
  integer: 'kindInteger',
  number: 'kindNumber',
  enum: 'kindEnum',
  id: 'kindID',
  server_key: 'kindServerKey',
  diagnostic: 'kindDiagnostic',
  rows: 'kindRows',
};

function goString(text) {
  return JSON.stringify(text);
}

function fieldLiteral(field, idKinds) {
  const parts = [`Name: ${goString(field.name)}`, `Kind: ${KIND_NAMES[field.type]}`];
  if (field.type === 'integer' || field.type === 'number')
    parts.push(`Min: ${field.minimum}`, `Max: ${field.maximum}`);
  if (field.type === 'enum')
    parts.push(`Values: []string{${field.values.map(goString).join(', ')}}`);
  if (field.type === 'id') parts.push(`MaxLength: ${idKinds.get(field.id).maxLength}`);
  if (field.type === 'diagnostic' || field.type === 'server_key')
    parts.push(`MaxLength: ${field.maxLength}`);
  if (field.type === 'rows') {
    parts.push(
      `MaxRows: ${field.maxRows}`,
      `Rows: []fieldSpec{${field.fields.map((sub) => fieldLiteral(sub, idKinds)).join(', ')}}`,
    );
  }
  return `{${parts.join(', ')}}`;
}

export function eventFieldsGo(catalog) {
  const lines = ['package eventfields', '', 'var specs = map[string][]fieldSpec{'];
  for (const event of catalog.events.filter((e) => e.status !== 'legacy')) {
    lines.push(`${goString(event.name)}: {`);
    for (const field of event.fields) lines.push(`${fieldLiteral(field, catalog.idKinds)},`);
    lines.push('},');
  }
  lines.push('}', '');
  return lines.join('\n');
}
