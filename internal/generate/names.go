package generate

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	separators = regexp.MustCompile(`[^A-Za-z0-9]+`)
	humps      = regexp.MustCompile(`[A-Z][a-z0-9]*|[a-z0-9]+`)
	initials   = map[string]string{"Id": "ID", "Ids": "IDs", "Url": "URL"}
)

// exported turns a name of the contract into an exported Go name.
func exported(name string) string {
	var out strings.Builder
	for _, part := range separators.Split(name, -1) {
		for _, hump := range humps.FindAllString(part, -1) {
			hump = strings.ToUpper(hump[:1]) + hump[1:]
			if known, ok := initials[hump]; ok {
				hump = known
			}
			out.WriteString(hump)
		}
	}
	return out.String()
}

// constant turns an enum value, SHOUTED or not, into the end of a constant's name.
func constant(value string) string {
	if value == strings.ToUpper(value) {
		value = strings.ToLower(value)
	}
	return exported(value)
}

// local is the same name for an argument.
func local(name string) string {
	first := []rune(exported(name))
	first[0] = unicode.ToLower(first[0])
	return string(first)
}
