package domain

const statusServerErrorFloor = 500

var repeatableMethods = map[string]bool{"GET": true, "HEAD": true, "OPTIONS": true, "TRACE": true, "PUT": true, "DELETE": true}

func RepeatableMethod(method string) bool { return repeatableMethods[method] }

func RetryableStatus(status int) bool {
	return status == statusTooManyRequests || status >= statusServerErrorFloor
}
