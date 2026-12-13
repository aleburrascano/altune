extension Strings {
    public enum Account {}
}

extension Strings.Account {
    public enum Auth {}
    public enum BackToSignIn {}
    public enum CheckEmail {}
    public enum ConfirmNewPasswordField {}
    public enum ConfirmPasswordField {}
    public enum Divider {}
    public enum EmailField {}
    public enum ForgotPassword {}
    public enum Form {}
    public enum Google {}
    public enum Link {}
    public enum LinkFailed {}
    public enum NewPassword {}
    public enum NewPasswordField {}
    public enum Oauth {}
    public enum PasswordField {}
    public enum PasswordRequirements {}
    public enum ResetLink {}
    public enum ResetRequest {}
    public enum Session {}
    public enum SignIn {}
    public enum SignOut {}
    public enum SignUp {}
    public enum WeakPassword {}
}

extension Strings.Account.Auth {
    public enum CredentialsCheck {}
    public enum EmailNotConfirmed {}
    public enum Network {}
    public enum Refused {}
    public enum ServerTrouble {}
    public enum SignUpClosed {}
    public enum Storage {}
    public enum Suspended {}
    public enum TooManyAttempts {}
    public enum Unreadable {}
    public enum WeakPassword {}
}

extension Strings.Account.Auth.CredentialsCheck {
    public static let failed = "That email and password don't match. Check them and try again."
}

extension Strings.Account.Auth.EmailNotConfirmed {
    public static let failed =
        "Confirm your email first. Check your inbox for the confirmation link, then sign in."
}

extension Strings.Account.Auth.Network {
    public static let failed = "Can't reach the server. Check your connection and try again."
}

extension Strings.Account.Auth.Refused {
    public static let failed = "Altune refused the request. Check your details and try again."
}

extension Strings.Account.Auth.ServerTrouble {
    public static let failed = "Altune is having trouble right now. Try again in a moment."
}

extension Strings.Account.Auth.SignUpClosed {
    public static let failed = "Sign-ups are closed right now."
}

extension Strings.Account.Auth.Storage {
    public static let failed = "This device couldn't save the session. Try again."
}

extension Strings.Account.Auth.Suspended {
    public static let failed = "This account is suspended."
}

extension Strings.Account.Auth.TooManyAttempts {
    public static let failed = "Too many attempts. Wait a moment and try again."
}

extension Strings.Account.Auth.Unreadable {
    public static let failed =
        "Altune sent a reply this app can't read. Try again, or update the app."
}

extension Strings.Account.Auth.WeakPassword {
    public static func failed(requirements: String) -> String {
        "Choose a stronger password. \(requirements)"
    }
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
    public enum Mismatch {}
    public static let title = "Confirm password"
}

extension Strings.Account.ConfirmPasswordField.Mismatch {
    public static let failed = "Passwords don't match."
}

extension Strings.Account.Divider {
    public static let body = "or"
}

extension Strings.Account.EmailField {
    public enum Invalid {}
    public static let title = "Email"
}

extension Strings.Account.EmailField.Invalid {
    public static let failed = "Enter a valid email address."
}

extension Strings.Account.ForgotPassword {
    public static let action = "Forgot password?"
}

extension Strings.Account.Form {
    public enum Invalid {}
}

extension Strings.Account.Form.Invalid {
    public static let failed = "Check the highlighted fields and try again."
}

extension Strings.Account.Google {
    public static let action = "Continue with Google"
    public static let title = "Google"
}

extension Strings.Account.Link {
    public enum Expired {}
    public enum Refused {}
    public enum Unreachable {}
}

extension Strings.Account.Link.Expired {
    public static let failed = "This link has expired. Request a new one from the sign-in screen."
}

extension Strings.Account.Link.Refused {
    public static let failed =
        "It may have expired or already been used. Request a new one from the sign-in screen."
}

extension Strings.Account.Link.Unreachable {
    public static let failed =
        "We could not reach the server. Check your connection and open the link again."
}

extension Strings.Account.LinkFailed {
    public static let title = "This link didn't work"
}

extension Strings.Account.NewPassword {
    public enum OthersRemain {}
    public static let action = "Update password"
    public static let failed = "Couldn't update your password. Please try again."
    public static let title = "Choose a new password"
}

extension Strings.Account.NewPassword.OthersRemain {
    public static let status = """
        Password updated. We couldn't sign out your other devices. They may still be signed in.
        """
}

extension Strings.Account.NewPasswordField {
    public static let title = "New password"
}

extension Strings.Account.Oauth {
    public static let failed = "Couldn't sign in with that provider. Please try again."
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

extension Strings.Account.PasswordRequirements {
    public static let body =
        "Use 8+ characters with upper- and lowercase letters, a number, and a symbol."
}

extension Strings.Account.ResetLink {
    public enum Expired {}
}

extension Strings.Account.ResetLink.Expired {
    public static let failed = "This reset link has expired. Request a new one."
}

extension Strings.Account.ResetRequest {
    public enum Sent {}
    public static let action = "Send reset link"
    public static let body = "Enter your email and we'll send you a link to choose a new password."
    public static let failed = "Couldn't send the reset email. Please try again."
    public static let title = "Reset your password"
}

extension Strings.Account.ResetRequest.Sent {
    public static let body = """
        If an account exists for that email, we've sent a reset link. Check your email and follow \
        it to choose a new password.
        """
}

extension Strings.Account.Session {
    public enum Restore {}
}

extension Strings.Account.Session.Restore {
    public static let failed = "Can't restore your session"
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
    public enum Reason {}
    public static let action = "Sign out"
    public static let confirm = "Sign out of Altune?"
}

extension Strings.Account.SignOut.Reason {
    public static func failed(reason: String) -> String {
        "Couldn't sign out. \(reason)"
    }
}

extension Strings.Account.SignUp {
    public enum Pitch {}
    public enum Prompt {}
    public enum Sent {}
    public static let action = "Sign up"
    public static let failed = "Couldn't create your account. Please try again."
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

extension Strings.Account.WeakPassword {
    public enum Characters {}
    public enum Length {}
    public enum Unknown {}
    public static let title = "Choose a stronger password."
}

extension Strings.Account.WeakPassword.Characters {
    public static let body = "It is missing a kind of character the server requires."
}
