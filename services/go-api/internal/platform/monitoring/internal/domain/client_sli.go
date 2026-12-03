package domain

const (
	HealthKeyPlayAttempt = "play_attempt"
	HealthKeyPlayOK      = "play_ok"
	HealthKeySignInOK    = "signin_ok"
)

const MaxHealthCountPerEvent = 100

type ClientSLICounts struct {
	PlayAttempt uint64
	PlayOK      uint64
	SignInOK    uint64
	AuthFailed  uint64
}

func (c ClientSLICounts) Play() (good, total uint64) {
	return min(c.PlayOK, c.PlayAttempt), c.PlayAttempt
}

func (c ClientSLICounts) SignIn() (good, total uint64) {
	return c.SignInOK, c.SignInOK + c.AuthFailed
}
