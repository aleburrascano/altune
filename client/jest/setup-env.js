const { faker } = require('@faker-js/faker');

const { FAKER_SEED } = require('./fakerSeed');

faker.seed(FAKER_SEED);

process.env.EXPO_PUBLIC_SUPABASE_URL =
  process.env.EXPO_PUBLIC_SUPABASE_URL || 'https://fixture.supabase.co';
process.env.EXPO_PUBLIC_SUPABASE_ANON_KEY =
  process.env.EXPO_PUBLIC_SUPABASE_ANON_KEY || 'fixture-anon-key';

const hermesAbortPolyfill = require('abort-controller/dist/abort-controller');
global.AbortController = hermesAbortPolyfill.AbortController;
global.AbortSignal = hermesAbortPolyfill.AbortSignal;

const files = require('@shared/files');

files.setDeviceFileStore(files.deviceFileStore);
