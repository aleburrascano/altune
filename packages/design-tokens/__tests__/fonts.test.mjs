import assert from 'node:assert/strict';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { assertFonts, fontProblems } from '../src/fonts.mjs';

const PACKAGE_ROOT = fileURLToPath(new URL('..', import.meta.url));

async function inFontsDir(files, run) {
  const dir = await mkdtemp(join(tmpdir(), 'design-tokens-fonts-'));
  try {
    await Promise.all(files.map((file) => writeFile(join(dir, file), 'x')));
    await run(dir);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
}

test('the committed fonts each ship with a license and cover every fontFamily token', async () => {
  await assertFonts(join(PACKAGE_ROOT, 'fonts'), join(PACKAGE_ROOT, 'tokens', 'typography.json'));
});

test('a font with its license beside it and a token naming it is accepted', async () => {
  await inFontsDir(['Inter_400Regular.ttf', 'Inter-OFL.txt'], async (dir) => {
    assert.deepEqual(await fontProblems(dir, ['Inter_400Regular']), []);
  });
});

test('a font file with no OFL text beside it is refused, naming the file and the missing license', async () => {
  await inFontsDir(
    ['Inter_400Regular.ttf', 'Lora_400Regular.ttf', 'Inter-OFL.txt'],
    async (dir) => {
      const problems = await fontProblems(dir, ['Inter_400Regular', 'Lora_400Regular']);
      assert.equal(problems.length, 1);
      assert.match(problems[0], /Lora_400Regular\.ttf has no Lora-OFL\.txt beside it/);
    },
  );
});

test('a font with its license beside it is accepted whatever its file type', async () => {
  await inFontsDir(
    ['Inter.otf', 'Inter_500Medium.woff', 'Inter_600SemiBold.woff2', 'Inter-OFL.txt'],
    async (dir) => {
      assert.deepEqual(await fontProblems(dir, []), []);
    },
  );
});

test('an .otf, .woff or .woff2 with no OFL text beside it is refused, naming the file', async () => {
  await inFontsDir(
    ['Inter_400Regular.otf', 'Inter_500Medium.woff', 'Inter_600SemiBold.woff2'],
    async (dir) => {
      const problems = await fontProblems(dir, []);
      assert.equal(problems.length, 3);
      assert.match(problems[0], /Inter_400Regular\.otf has no Inter-OFL\.txt beside it/);
      assert.match(problems[1], /Inter_500Medium\.woff has no Inter-OFL\.txt beside it/);
      assert.match(problems[2], /Inter_600SemiBold\.woff2 has no Inter-OFL\.txt beside it/);
    },
  );
});

test('a fontFamily token that names no file is refused, naming the token', async () => {
  await inFontsDir(['Inter_400Regular.ttf', 'Inter-OFL.txt'], async (dir) => {
    const problems = await fontProblems(dir, ['Inter_400Regular', 'Inter_900Black']);
    assert.equal(problems.length, 1);
    assert.match(problems[0], /fontFamily token Inter_900Black names no file/);
  });
});

test('the build error lists every problem at once', async () => {
  await inFontsDir(['Lora_400Regular.ttf'], async (dir) => {
    const typography = join(dir, 'typography.json');
    await writeFile(
      typography,
      JSON.stringify({ fontFamily: { $type: 'fontFamily', body: { $value: 'Inter_400Regular' } } }),
    );
    await assert.rejects(assertFonts(dir, typography), (error) => {
      assert.match(error.message, /Lora_400Regular\.ttf has no Lora-OFL\.txt/);
      assert.match(error.message, /fontFamily token Inter_400Regular names no file/);
      return true;
    });
  });
});
