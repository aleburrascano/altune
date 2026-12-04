const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../no-handwritten-wire-literals');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const options = [
  {
    types: {
      TrackResponse: {
        keys: ['id', 'title', 'artist', 'acquisition_status'],
        builder: 'trackResponseFactory',
      },
      PlaylistResponse: { keys: ['id', 'name', 'track_count'], builder: 'playlistResponseFactory' },
      PlaylistDetailResponse: {
        keys: ['id', 'name', 'track_count', 'tracks'],
        builder: 'playlistDetailResponseFactory',
      },
    },
  },
];

const TRACK = "{ id: 't1', title: 'A', artist: 'B', acquisition_status: 'ready' }";

ruleTester.run('no-handwritten-wire-literals', rule, {
  valid: [
    { code: 'const track = trackResponseFactory.build();', options },
    { code: "const track = trackResponseFactory.build({ title: 'A' });", options },
    {
      code: `const track = trackResponseFactory.build(${TRACK});`,
      options,
    },
    { code: `const tracks = trackResponseFactory.buildList(2, ${TRACK});`, options },
    {
      code: "const failed = { ...track, acquisition_status: 'failed', failure_reason: 'x' };",
      options,
    },
    { code: "const entry = { id: 't1', title: 'A' };", options },
    { code: 'const playlist = { id: 1, name: "p" };', options },
    {
      code: `const trackResponseFactory = Factory.define(() => (${TRACK}));`,
      filename: 'jest/factories.ts',
      options,
    },
    {
      code: `const factory = Factory.define(({ params }) => { return { tracks: [${TRACK}] }; });`,
      filename: 'jest/factories.ts',
      options,
    },
    { code: "const partial = { id: 't1', title: 'A', artist: 'B' };", options },
    { code: `const track = ${TRACK};`, options: [{ types: {} }] },
    { code: `expect(result).toEqual(${TRACK});`, options },
    { code: `expect(result).toEqual([${TRACK}]);`, options },
    { code: `expect(send).toHaveBeenCalledWith({ body: ${TRACK} });`, options },
  ],
  invalid: [
    {
      code: `const track = ${TRACK};`,
      options,
      errors: [
        { messageId: 'literal', data: { type: 'TrackResponse', builder: 'trackResponseFactory' } },
      ],
    },
    {
      code: `reply({ items: [${TRACK}] });`,
      options,
      errors: [
        { messageId: 'literal', data: { type: 'TrackResponse', builder: 'trackResponseFactory' } },
      ],
    },
    {
      code: `const track = { ...base, id: 't1', 'title': 'A', artist: 'B', acquisition_status: 'ready' };`,
      options,
      errors: [{ messageId: 'literal' }],
    },
    {
      code: `trackResponseFactory.build({ nested: ${TRACK} });`,
      options,
      errors: [{ messageId: 'literal' }],
    },
    {
      code: `const playlist = { id: 'p', name: 'n', track_count: 0, extra: 1 };`,
      options,
      errors: [
        {
          messageId: 'literal',
          data: { type: 'PlaylistResponse', builder: 'playlistResponseFactory' },
        },
      ],
    },
    {
      code: `const detail = { id: 'p', name: 'n', track_count: 0, tracks: [] };`,
      options,
      errors: [
        {
          messageId: 'literal',
          data: { type: 'PlaylistDetailResponse', builder: 'playlistDetailResponseFactory' },
        },
      ],
    },
    {
      code: `expect(make(${TRACK})).toBe(1);`,
      options,
      errors: [{ messageId: 'literal' }],
    },
    {
      code: `const track = make(${TRACK});`,
      options,
      errors: [{ messageId: 'literal' }],
    },
    {
      code: `cache.create(${TRACK});`,
      options,
      errors: [{ messageId: 'literal' }],
    },
    {
      code: `const trackResponseFactory = Factory.define(() => (${TRACK}));`,
      filename: '__tests__/x.test.ts',
      options,
      errors: [{ messageId: 'literal' }],
    },
  ],
});
