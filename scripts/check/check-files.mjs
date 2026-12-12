import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const LISTER = fileURLToPath(new URL('./check-files.sh', import.meta.url));

export function checkFiles(root) {
  const out = execFileSync('bash', [LISTER, root], { encoding: 'utf8' });
  return out
    .split('\n')
    .filter(Boolean)
    .map((line) => {
      const [id, file] = line.split('\t');
      return { id, file };
    });
}
