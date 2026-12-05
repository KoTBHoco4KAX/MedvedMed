package model

import "regexp"

type EmergencyRule struct {
	ID      string
	Title   string
	Reason  string
	Pattern *regexp.Regexp
	Custom  func(text string, age int, isChild bool) bool
}

func (r *EmergencyRule) Matches(text string, age int, isChild bool) bool {
	if r.Custom != nil {
		return r.Custom(text, age, isChild)
	}
	return r.Pattern != nil && r.Pattern.MatchString(text)
}
