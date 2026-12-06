package cli

import "strings"

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}

// Convert name to a valid Go identifier
// Assume name is ascii only and it starts with a letter
// If name contains a non-alphanumeric character,
// omit it and convert the next alphanumeric character to upper case
// If capFirst is true, the first character is also converted to upper case.

func Identifier(name string, capFirst bool) string {
	var b strings.Builder
	b.Grow(len(name))
	up := capFirst
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !isAlnum(c) {
			up = true
			continue
		}
		if up {
			c = upper(c)
			up = false
		}
		b.WriteByte(c)
	}
	return b.String()
}
