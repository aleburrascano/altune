`account` owns how a person signs in, signs up, resets a password, comes back from an emailed or OAuth link, and signs out, and the words that tell them why it failed.

`SignInScreen`, `SignUpScreen` and `ForgotPasswordScreen` are labelled forms that validate on submit, keep what was typed when the server refuses, say why in one sentence, and cannot run twice while one is pending. Sign-in and sign-up also offer Google (`OAuthButtons`, a full-page redirect). `AuthLinkScreen` is the page behind `/auth/callback`, `/auth/confirm` and `/auth/recovery`: it reads the credential from the address (the `code` the server redirects every emailed and OAuth link with, spent with the stored PKCE verifier, or a `token_hash` as a fallback; or the `error` the server redirected with, shown as plain text), removes it from the address bar, spends it once and either goes home, opens `ResetPasswordScreen` (recovery) or says the link did not work. `ResetPasswordScreen` sets the new password, then ends the other sessions (one retry) and says so if it could not. `SignOutButton` asks first, since signing out ends the session, and a failed sign-out says so and stays usable.

Every signed-out page is drawn by `AuthPage`: a form column beside a brand panel on the hero gradient (a header band on a phone). The styles are at the end of `src/styles.css`.

Every control a person uses here goes through the action wrapper (`ActionLink`, `useJourneyAction`), and each flow sends its journey events: the screen starts the journey when the person acts, `shell/` (`createAccountFlows`, handed to screens through `AccountProvider`) ends it with the outcome, and `shell/sessionTelemetry.ts` reports the session lifecycle (`app_opened`, `session_resolved`, refresh, `session_state`) from what `@shared/auth` observes. A failed telemetry call never blocks a sign-in, and the OAuth journey survives the full-page redirect through `ports/oauthJourneyStore.ts`.

The routes are in `web/view/Routes.tsx`; the paths are `ACCOUNT_PATH` and, for the three link pages, `AUTH_LANDING_PATH` from `@shared/auth`, which is also where the emailed links are told to land.

Left out of the Expo version because they only exist on a phone: deep links and the native browser session, the recovery unlock store (here the reset page opens only when the link page navigated to it, which the router carries in its history state, stamped with the time; the form closes five minutes after, as Expo's unlock does, and the cases are in `spec/cases/account/recovery-window.json`), the sign-in health tally and the failure report to `/v1/public/auth-failures`. Also left out: the client-side attempt lockout, since the server already answers a flood with a 429, which is worded as "Too many attempts". There is no profile, no change-password-while-signed-in and no delete account in the Expo web build, so there is none here.

## Must not

- Classify an auth error here: `@shared/auth` turns every failure into a reason, and this module only words it.
- Say the credentials are wrong for any reason but `invalid_credentials`: a network or rate-limit failure worded as a wrong password sends the person to reset a password that is fine. Sign-up never says the address is taken: `already_registered` shows the generic sentence, so the form cannot be used to find out who has an account.
- Spend one emailed or OAuth credential twice: `createLinkCompleter` hands a second delivery of the same credential the first one's outcome, so a link that worked is not shown as a failure, and a link that failed may be tried again.
- Show the reset form to anyone the link page did not send: `ResetPasswordScreen` without the recovery entry in the router state shows "This link isn't valid".
- Offer sign-out without its confirm step: it ends the session, and a mis-click cannot be undone.
- Show a failed sign-out as done: the prompt says it failed and stays, so the person can retry.
