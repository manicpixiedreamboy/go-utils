package utils

// ! Ternary absolutely WILL execute your statements in onSuccess and onFailure
func Ternary[K any](condition bool, onSuccess, onFailure K) K {
	if condition {
		return onSuccess
	} else {
		return onFailure
	}
}
