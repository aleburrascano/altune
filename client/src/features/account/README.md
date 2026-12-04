`account` owns how a person signs in, signs up, resets a password, returns from an email link, and what the signed-in account shows: its email and the sign-out action.

## Must not

- Classify a Supabase error outside `adapters/supabase`: its error codes and statuses would spread into the views, and a new provider code would then change many files instead of one.
- Spend one email or OAuth credential twice: a link works once, so a second exchange shows a false failure for a person who is already signed in. `createAuthIntents` and the consumed-credential store own this.
- Keep the attempt lockout, the recovery unlock or the sign-in health as module-level state: sign-out must clear them, so the next account never inherits the previous one's lockout or unlock window.
- Say the credentials are wrong for any other failure than `invalid_credentials`: a network or rate-limit failure worded as a wrong password sends the person to reset a password that is fine.
- Answer an intent kind it has no branch for with a refusal: `completeAuthIntent` ends its switch with `unhandled`, so a new kind fails loudly in tests instead of being exchanged as OAuth.
- Offer sign-out without its confirm step: it ends the session, and a mis-tap cannot be undone. `buildSignOutAction` builds the row and its confirm together, and `mobile` hands it to the settings screen through `settingsToAccount`.
- Show a failed sign-out as done: the row says it failed and stays usable, so the person can retry.
