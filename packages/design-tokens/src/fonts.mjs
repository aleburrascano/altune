import { readFile, readdir } from 'node:fs/promises';
import { join } from 'node:path';

const FONT_EXTENSION = '.ttf';

export function licenseFor(fontFile) {
  return `${fontFile.split('_')[0]}-OFL.txt`;
}

export async function familiesIn(typographyPath) {
  const tokens = JSON.parse(await readFile(typographyPath, 'utf8'));
  return Object.entries(tokens.fontFamily)
    .filter(([name]) => !name.startsWith('$'))
    .map(([, token]) => token.$value);
}

export async function fontProblems(fontsDir, families) {
  const present = new Set(await readdir(fontsDir));
  const fontFiles = [...present].filter((file) => file.endsWith(FONT_EXTENSION));
  const problems = [];
  for (const file of fontFiles) {
    const license = licenseFor(file);
    if (!present.has(license)) {
      problems.push(`${file} has no ${license} beside it; the OFL requires the license text to ship with the font`);
    }
  }
  for (const family of families) {
    if (!present.has(`${family}${FONT_EXTENSION}`)) {
      problems.push(`the fontFamily token ${family} names no file; expected ${family}${FONT_EXTENSION} in ${fontsDir}`);
    }
  }
  return problems;
}

export async function assertFonts(fontsDir, typographyPath) {
  const problems = await fontProblems(fontsDir, await familiesIn(typographyPath));
  if (problems.length > 0) {
    throw new Error(problems.join('\n'));
  }
}
