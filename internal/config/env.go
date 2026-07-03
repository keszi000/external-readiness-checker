package config

import (
	"fmt"
	"os"
	"regexp"
)

var envPattern = regexp.MustCompile(`[$][{]([A-Za-z_][A-Za-z0-9_]*)(?:(:-|:[?])([^}]*))?[}]`)

func ExpandEnv(input string) (string, error) {
	var expandErr error

	output := envPattern.ReplaceAllStringFunc(input, func(match string) string {
		if expandErr != nil {
			return ""
		}

		parts := envPattern.FindStringSubmatch(match)
		if len(parts) != 4 {
			return match
		}

		name := parts[1]
		operator := parts[2]
		operand := parts[3]
		value, ok := os.LookupEnv(name)

		switch operator {
		case "":
			if !ok {
				return ""
			}
			return value
		case ":-":
			if !ok || value == "" {
				return operand
			}
			return value
		case ":?":
			if ok && value != "" {
				return value
			}
			if operand == "" {
				operand = fmt.Sprintf("%s is required", name)
			}
			expandErr = fmt.Errorf("%s", operand)
			return ""
		default:
			return match
		}
	})

	if expandErr != nil {
		return "", expandErr
	}

	return output, nil
}
