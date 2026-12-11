extension Strings {
    public enum Account {}
}

extension Strings.Account {
    public enum BackToSignIn {}
    public enum CheckEmail {}
    public enum ConfirmNewPasswordField {}
    public enum ConfirmPasswordField {}
    public enum Divider {}
    public enum EmailField {}
    public enum ForgotPassword {}
    public enum Google {}
    public enum LinkFailed {}
    public enum NewPassword {}
    public enum NewPasswordField {}
    public enum PasswordField {}
    public enum ResetRequest {}
    public enum SignIn {}
    public enum SignOut {}
    public enum SignUp {}
}

extension Strings.Account.BackToSignIn {
    public static let action = "Back to sign in"
}

extension Strings.Account.CheckEmail {
    public enum Tagline {}
    public static let title = "Check your email"
}

extension Strings.Account.CheckEmail.Tagline {
    public static let title = "Almost there."
}

extension Strings.Account.ConfirmNewPasswordField {
    public static let title = "Confirm new password"
}

extension Strings.Account.ConfirmPasswordField {
    public static let title = "Confirm password"
}

extension Strings.Account.Divider {
    public static let body = "or"
}

extension Strings.Account.EmailField {
    public static let title = "Email"
}

extension Strings.Account.ForgotPassword {
    public static let action = "Forgot password?"
}

extension Strings.Account.Google {
    public static let action = "Continue with Google"
    public static let title = "Google"
}

extension Strings.Account.LinkFailed {
    public static let title = "This link didn't work"
}

extension Strings.Account.NewPassword {
    public static let action = "Update password"
    public static let title = "Choose a new password"
}

extension Strings.Account.NewPasswordField {
    public static let title = "New password"
}

extension Strings.Account.PasswordField {
    public enum Hide {}
    public enum Show {}
    public static let title = "Password"
}

extension Strings.Account.PasswordField.Hide {
    public static let label = "Hide password"
}

extension Strings.Account.PasswordField.Show {
    public static let label = "Show password"
}

extension Strings.Account.ResetRequest {
    public enum Sent {}
    public static let action = "Send reset link"
    public static let body = "Enter your email and we'll send you a link to choose a new password."
    public static let title = "Reset your password"
}

extension Strings.Account.ResetRequest.Sent {
    public static let body = """
        If an account exists for that email, we've sent a reset link. Check your email and follow \
        it to choose a new password.
        """
}

extension Strings.Account.SignIn {
    public enum Prompt {}
    public enum Welcome {}
    public static let action = "Sign in"
}

extension Strings.Account.SignIn.Prompt {
    public static let body = "No account?"
}

extension Strings.Account.SignIn.Welcome {
    public static let title = "Welcome back."
}

extension Strings.Account.SignOut {
    public static let action = "Sign out"
    public static let confirm = "Sign out of Altune?"
}

extension Strings.Account.SignUp {
    public enum Pitch {}
    public enum Prompt {}
    public enum Sent {}
    public static let action = "Sign up"
}

extension Strings.Account.SignUp.Pitch {
    public static let title = "Every song you own, in one place."
}

extension Strings.Account.SignUp.Prompt {
    public static let body = "Have an account?"
}

extension Strings.Account.SignUp.Sent {
    public static let body = """
        We've sent you a link to confirm your account. Open it on this device to finish signing \
        up.
        """
}
