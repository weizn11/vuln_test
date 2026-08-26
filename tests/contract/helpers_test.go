package contract_test

import "strings"

func stringReader(v string) *strings.Reader {
	return strings.NewReader(v)
}
