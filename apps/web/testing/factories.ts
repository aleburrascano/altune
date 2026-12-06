import type { components } from '@generated/wire.generated';
import { Factory } from '@testing/factory';

type Schemas = components['schemas'];

const FAR_FUTURE_EXPIRY_S = 4_102_444_800;
const ONE_HOUR_S = 3600;
const LONG_AGO = '2026-01-01T00:00:00Z';

export const userBodyFactory = Factory.define<Schemas['UserBody']>(() => ({
  id: 'user-1',
  aud: 'authenticated',
  role: 'authenticated',
  email: 'ada@example.com',
  email_confirmed_at: LONG_AGO,
  phone: '',
  confirmed_at: LONG_AGO,
  last_sign_in_at: LONG_AGO,
  app_metadata: null,
  user_metadata: null,
  identities: [],
  created_at: LONG_AGO,
  updated_at: LONG_AGO,
  is_anonymous: false,
}));

export const tokenBodyFactory = Factory.define<Schemas['TokenBody']>(() => ({
  access_token: 'access-1',
  token_type: 'bearer',
  expires_in: ONE_HOUR_S,
  expires_at: FAR_FUTURE_EXPIRY_S,
  user: userBodyFactory.build(),
}));

export const errorBodyFactory = Factory.define<Schemas['ErrorBody']>(() => ({
  code: 400,
  error_code: 'unexpected_failure',
  msg: 'the auth server refused the request',
}));
