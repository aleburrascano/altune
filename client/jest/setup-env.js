const { faker } = require('@faker-js/faker');

const { FAKER_SEED } = require('./fakerSeed');

faker.seed(FAKER_SEED);

process.env.EXPO_PUBLIC_AUTH_URL =
  process.env.EXPO_PUBLIC_AUTH_URL || 'https://fixture.altune.test';

const hermesAbortPolyfill = require('abort-controller/dist/abort-controller');
global.AbortController = hermesAbortPolyfill.AbortController;
global.AbortSignal = hermesAbortPolyfill.AbortSignal;
