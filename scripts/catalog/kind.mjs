export const EXACT = 1_000_000;

export function exactMatch(claim, id) {
  return claim === id ? EXACT : -1;
}

export function starMatch(claim, id) {
  if (claim === id) return EXACT;
  return claim.endsWith('*') && id.startsWith(claim.slice(0, -1)) ? claim.length - 1 : -1;
}

export function prefixMatch(separator) {
  return (claim, id) => {
    if (claim === id) return EXACT;
    if (claim.endsWith('*')) return id.startsWith(claim.slice(0, -1)) ? claim.length - 1 : -1;
    return id.startsWith(`${claim}${separator}`) ? claim.length + 1 : -1;
  };
}

export function defineKind(spec) {
  const field = spec.field === undefined ? spec.name : spec.field;
  return {
    shared: false,
    specificity: exactMatch,
    claimsOf: (feature) => feature[field] ?? [],
    describe: (id) => `${spec.name} ${id}`,
    derivedFrom: 'another catalog',
    ...spec,
    field,
  };
}

export function sourceFiles(ctx, dirs, extensions) {
  return dirs
    .filter((dir) => ctx.files.isDirectory(dir))
    .flatMap((dir) => ctx.files.list(dir))
    .filter((path) => extensions.some((ext) => path.endsWith(ext)));
}
