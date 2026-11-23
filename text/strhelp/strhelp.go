// Package strhelp provides helpers to work with strings.
package strhelp

// Separator returns the string with separator if needed.
func Separator(prev, sep, after string) string {
	if prev == "" {
		return after
	}
	if after == "" {
		return prev
	}
	return prev + sep + after
}

// Parenthesis returns parenthesis added around text if any.
func Parenthesis(msg string) string {
	if msg == "" {
		return ""
	}
	return "(" + msg + ")"
}

// Bracket returns brackets added around text if any.
func Bracket(msg string) string {
	if msg == "" {
		return ""
	}
	return "[" + msg + "]"
}

// YesNo returns Yes or No according to the bool value.
func YesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}
