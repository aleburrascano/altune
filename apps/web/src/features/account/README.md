`account` owns how a person signs in and signs out, and the words that tell them why it failed.

`SignInScreen` is the email and password form: it keeps what was typed when a sign-in fails, says why in one sentence, and cannot run twice while one is pending. `SignOutButton` asks first, since signing out ends the session, and a failed sign-out says so and stays usable. Sign-up, password reset and OAuth are not built yet.

## Must not

- Classify an auth error here: `@shared/auth` turns every failure into a `SignInFailureReason`, and this module only words it.
- Say the credentials are wrong for any reason but `invalid_credentials`: a network or rate-limit failure worded as a wrong password sends the person to reset a password that is fine.
- Offer sign-out without its confirm step: it ends the session, and a mis-click cannot be undone.
- Show a failed sign-out as done: the prompt says it failed and stays, so the person can retry.
