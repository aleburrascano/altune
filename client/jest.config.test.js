const { describe, it } = require('node:test');
const assert = require('node:assert');

const { transformSync } = require('@babel/core');
const reactCompiler = require('babel-plugin-react-compiler');

const config = require('./jest.config.js');

const GREETING = 'export function Greeting({ name }) { return <p>{name}</p>; }';
const COMPILER_RUNTIME = 'react/compiler-runtime';

describe('jest worker memory', () => {
  it('caps the workers once, for both projects, so earlyoom on the shared CI box does not kill one', () => {
    assert.strictEqual(config.maxWorkers, 2);
    assert.strictEqual(config.workerIdleMemoryLimit, '1G');
    for (const project of config.projects) {
      assert.strictEqual(project.maxWorkers, undefined);
      assert.strictEqual(project.workerIdleMemoryLimit, undefined);
    }
  });
});

describe('jest image assets', () => {
  it('maps a required png to a number in both projects, as Metro does, ahead of the path aliases', () => {
    for (const project of config.projects) {
      const patterns = Object.keys(project.moduleNameMapper);
      const png = patterns.find((pattern) => new RegExp(pattern).test('@assets/artwork.png'));
      assert.strictEqual(png, '\\.png$');
      assert.strictEqual(
        typeof require(project.moduleNameMapper[png].replace('<rootDir>', __dirname)),
        'number',
      );
    }
  });
});

describe('jest transform', () => {
  it('runs the React Compiler in both projects, so tests exercise the code the app ships', () => {
    for (const project of config.projects) {
      const babelEntries = Object.values(project.transform).filter(
        (entry) => Array.isArray(entry) && entry[0] === 'babel-jest',
      );
      assert.strictEqual(babelEntries.length, 1);
      assert.strictEqual(babelEntries[0][1].caller.supportsReactCompiler, true);
    }
  });
});

describe('React Compiler build', () => {
  it('compiles app code through babel.config.js when the bundler supports it, so app.json keeps it on', () => {
    const { code } = transformSync(GREETING, {
      filename: `${__dirname}/src/Greeting.tsx`,
      cwd: __dirname,
      configFile: `${__dirname}/babel.config.js`,
      caller: { name: 'metro', bundler: 'metro', platform: 'ios', supportsReactCompiler: true },
    });
    assert.ok(code.includes(COMPILER_RUNTIME));
  });

  it('compiles a component with the pinned plugin on its own, so a bad upgrade fails here', () => {
    const { code } = transformSync(GREETING, {
      filename: 'Greeting.tsx',
      configFile: false,
      babelrc: false,
      parserOpts: { plugins: ['jsx'] },
      plugins: [[reactCompiler, { target: '19' }]],
    });
    assert.ok(code.includes(COMPILER_RUNTIME));
  });
});
