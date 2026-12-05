import type { SupabaseClient } from '@supabase/supabase-js';

export { createClient } from '@supabase/supabase-js';

export type GoTrueAuth = SupabaseClient['auth'];

export const GOTRUE_PLACEHOLDER_APIKEY = 'gotrue-ignores-the-apikey';
