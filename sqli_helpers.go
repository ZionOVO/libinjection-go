package libinjection

import (
	"strings"
)

func flag2Delimiter(flag int) byte {
	switch {
	case (flag & sqliFlagQuoteSingle) != 0:
		return byteSingle
	case (flag & sqliFlagQuoteDouble) != 0:
		return byteDouble
	default:
		return byteNull
	}
}

// OK! "	\"	" one backslash = escaped!
//
//		   "   \\"	" two backslash = not escaped!
//	    "  \\\"	" three backslash = escaped!
func isBackslashEscaped(str string) bool {
	if strings.IndexByte(str, '\\') == -1 {
		return false
	}

	var count = 0
	for i := len(str) - 1; i >= 0; i-- {
		if str[i] == '\\' {
			count++
		} else {
			break
		}
	}
	// if number of backslashes is odd, it is escaped
	return count%2 != 0
}

func isDoubleDelimiterEscaped(str string) bool {
	return len(str) >= 2 && str[0] == str[1]
}

func isByteWhite(ch byte) bool {
	// ' '  space is 0x32
	// '\t  0x09 \011 horizontal tab
	// '\n' 0x0a \012 new line
	// '\v' 0x0b \013 vertical tab
	// '\f' 0x0c \014 new page
	// '\r' 0x0d \015 carriage return
	// 0x00 \000 null (oracle)
	// 0xa0 \240 is Latin-1
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\v' || ch == '\f' || ch == '\r' || ch == '\240' || ch == '\000'
}

// Find the largest string containing certain characters.
//
// if accept is "ABC", then this function would be similar to
// regexp.match(str, "[ABC]*")
func strLenSpn(s string, length int, accept string) int {
	for i := 0; i < length; i++ {
		if strings.IndexByte(accept, s[i]) == -1 {
			return i
		}
	}

	return length
}

func strLenCSpn(s string, length int, accept []byte) int {
	for i := 0; i < length; i++ {
		if accept[s[i]] == 1 {
			return i
		}
	}

	return length
}

// This detects MySQL comments, comments that
// start with /x! We just ban these now but
// previously we attempted to parse the inside.
//
// For reference:
// the form of /x![anything]x/ or /x!12345[anything]x/
//
// MySQL3 (maybe 4), allowed this:
//
//	/x!0selectx/ 1;
//
// where 0 could be any number
//
// The last version of MySQL 3 was in 2003.
//
// It is unclear if the MySQL 3 syntax was allowed
// in MySQL 4. The last version of MySQL 4 was in 2008.
func isMysqlComment(s string, pos int) bool {
	// so far...
	// s[pos] == '/' && s[pos+1] == '*'
	if pos+2 >= len(s) {
		return false
	}

	if s[pos+2] != '!' {
		return false
	}

	return true
}

func toUpperCmp(expectedUpper, s string) bool {
	if len(expectedUpper) != len(s) {
		return false
	}
	for i := 0; i < len(expectedUpper); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 0x20
		}
		if expectedUpper[i] != c {
			return false
		}
	}
	return true
}

func searchKeyword(key string, keywords map[string]byte) byte {
	if len(key) <= tokenSize {
		var upper [tokenSize]byte
		for i := 0; i < len(key); i++ {
			ch := key[i]
			if ch >= 0x80 {
				return searchUnicodeKeyword(key, keywords)
			}
			if ch >= 'a' && ch <= 'z' {
				ch -= 'a' - 'A'
			}
			upper[i] = ch
		}
		if val, ok := keywords[string(upper[:len(key)])]; ok {
			return val
		}
		return byteNull
	}

	return searchUnicodeKeyword(key, keywords)
}

func searchUnicodeKeyword(key string, keywords map[string]byte) byte {
	if val, ok := keywords[strings.ToUpper(key)]; ok {
		return val
	}

	return byteNull
}

func isBenignModuloWords(input string) bool {
	first := 0
	for first < len(input) {
		current := input[first]
		if current > 32 && current != 127 && current != 160 {
			break
		}
		first++
	}
	if first == len(input) || input[first] != '%' {
		return false
	}
	previousWord := false
	lastWord := ""
	lastCategory := byteNull
	for index := 0; index < len(input); {
		current := input[index]
		if current <= 32 || current == 127 || current == 160 {
			index++
			continue
		}
		if current == '%' {
			previousWord = false
			index++
			continue
		}
		if current < 'A' || current > 'Z' && current < 'a' || current > 'z' {
			return false
		}
		if previousWord {
			// Whitespace-separated bare words can merge into a SQL phrase.
			return false
		}
		start := index
		for index < len(input) {
			current = input[index]
			if current < 'A' || current > 'Z' && current < 'a' || current > 'z' {
				break
			}
			index++
		}
		word := input[start:index]
		category := lastCategory
		if word != lastWord {
			category = searchKeyword(word, sqlKeywords)
			lastWord = word
			lastCategory = category
		}
		if category != byteNull && category != sqliTokenTypeBareWord {
			return false
		}
		previousWord = true
	}
	return true
}
