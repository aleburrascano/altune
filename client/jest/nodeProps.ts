type PropRecord = Readonly<Record<string, unknown>>;

interface WithProps {
  readonly props: unknown;
}

function isPropRecord(value: unknown): value is PropRecord {
  return typeof value === 'object' && value !== null;
}

export function propOf(node: WithProps, name: string): unknown {
  return isPropRecord(node.props) ? node.props[name] : undefined;
}

function recordPropOf(node: WithProps, name: string): PropRecord {
  const value = propOf(node, name);
  return isPropRecord(value) ? value : {};
}

export function flatStyle(style: unknown): Record<string, unknown> {
  if (Array.isArray(style)) {
    return style.reduce<Record<string, unknown>>(
      (merged, part: unknown) => ({ ...merged, ...flatStyle(part) }),
      {},
    );
  }
  return isPropRecord(style) ? { ...style } : {};
}

export function styleOf(node: WithProps): Record<string, unknown> {
  return flatStyle(propOf(node, 'style'));
}

export function stateOf(node: WithProps): PropRecord {
  return recordPropOf(node, 'accessibilityState');
}
