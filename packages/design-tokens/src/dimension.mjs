export function pixels(value, label) {
  const isObject = value !== null && typeof value === 'object' && !Array.isArray(value);
  if (!isObject || typeof value.value !== 'number' || !Number.isFinite(value.value)) {
    throw new Error(
      `${label}: a dimension is an object with a numeric value and a unit (DTCG 2025.10)`,
    );
  }
  if (value.unit !== 'px') {
    throw new Error(`${label}: unit ${JSON.stringify(value.unit)} is not supported; only "px" is`);
  }
  return value.value;
}
