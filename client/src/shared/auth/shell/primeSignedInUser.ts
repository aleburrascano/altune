import { supabase } from '@shared/auth/adapters/supabase/authActions';
import { primeSignedInState } from '@shared/session';
import { warn } from '@shared/log';

export async function primeSignedInUser(): Promise<void> {
  try {
    const { data: sessionData } = await supabase.auth.getSession();
    primeSignedInState(sessionData.session ? 'signed-in' : 'signed-out');
  } catch (error) {
    warn('[auth] headless sign-in prime failed', error);
  }
}
