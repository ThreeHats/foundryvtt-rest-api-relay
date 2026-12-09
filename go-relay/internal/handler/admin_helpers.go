package handler

import "strconv"

func parseAdminSubject(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
