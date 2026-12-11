export const strings = {
  account: {
    backToSignIn: {
      action: 'Back to sign in',
    },
    checkEmail: {
      title: 'Check your email',
    },
    confirmLink: {
      status: 'Confirming your email…',
    },
    confirmNewPasswordField: {
      title: 'Confirm new password',
    },
    confirmPasswordField: {
      title: 'Confirm password',
    },
    divider: {
      body: 'or',
    },
    emailField: {
      title: 'Email',
    },
    forgotPassword: {
      action: 'Forgot password?',
    },
    google: {
      action: 'Continue with Google',
      pending: {
        status: 'Opening Google…',
      },
    },
    invalidLink: {
      action: 'Request a new link',
      title: "This link isn't valid",
    },
    linkFailed: {
      title: "This link didn't work",
    },
    newPassword: {
      action: 'Update password',
      pending: {
        status: 'Updating…',
      },
      title: 'Choose a new password',
    },
    newPasswordField: {
      title: 'New password',
    },
    oauthLink: {
      status: 'Signing you in…',
    },
    otherWays: {
      label: 'Other ways to sign in',
    },
    passwordField: {
      title: 'Password',
    },
    passwordUpdated: {
      action: 'Continue to Altune',
      title: 'Password updated',
    },
    recoveryLink: {
      status: 'Checking your reset link…',
    },
    resetRequest: {
      action: 'Send reset link',
      body: "Enter your email and we'll send you a link to choose a new password.",
      pending: {
        status: 'Sending…',
      },
      sent: {
        body: "If an account exists for that email, we've sent a reset link. Check your email and follow it to choose a new password.",
      },
      title: 'Reset your password',
    },
    signIn: {
      action: 'Sign in',
      pending: {
        status: 'Signing in…',
      },
      prompt: {
        body: 'No account?',
      },
      title: 'Sign in',
    },
    signOut: {
      action: 'Sign out',
      confirm: 'Sign out of Altune?',
      dialog: {
        label: 'Confirm sign out',
      },
      pending: {
        status: 'Signing out…',
      },
    },
    signUp: {
      action: 'Sign up',
      pending: {
        status: 'Signing up…',
      },
      prompt: {
        body: 'Have an account?',
      },
      sent: {
        body: "We've sent you a link to confirm your account. Open it on this device to finish signing up.",
      },
      title: 'Create your account',
    },
  },
  common: {
    cancel: {
      action: 'Cancel',
    },
    retry: {
      action: 'Try again',
    },
    working: {
      status: 'Working…',
    },
  },
} as const;
