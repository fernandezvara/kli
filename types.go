// cli/types.go
package kli

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ValueType represents the expected type of a configuration value
type ValueType int

const (
	TypeString ValueType = iota
	TypeInt64
	TypeFloat64
	TypeBool
	TypeDuration
	TypeStringSlice
	TypeInt64Slice
)

func (t ValueType) String() string {
	switch t {
	case TypeString:
		return "string"
	case TypeInt64:
		return "int64"
	case TypeFloat64:
		return "float64"
	case TypeBool:
		return "bool"
	case TypeDuration:
		return "duration"
	case TypeStringSlice:
		return "[]string"
	case TypeInt64Slice:
		return "[]int64"
	default:
		return "unknown"
	}
}

// isSlice reports whether values of the type are lists
func (t ValueType) isSlice() bool {
	return t == TypeStringSlice || t == TypeInt64Slice
}

// SourceType represents a configuration source type
type SourceType int

const (
	SourceDefault SourceType = iota
	SourceFlag
	SourceEnv
	SourceFile
)

func (s SourceType) String() string {
	switch s {
	case SourceDefault:
		return "default"
	case SourceFlag:
		return "flag"
	case SourceEnv:
		return "environment"
	case SourceFile:
		return "file"
	default:
		return "unknown"
	}
}

// SourcePriority defines the priority order for configuration sources
type SourcePriority []SourceType

// Common priority presets
var (
	// PriorityFlagEnvFileDefault sets Flag > Env > File > Default priority (current default)
	PriorityFlagEnvFileDefault = SourcePriority{SourceFlag, SourceEnv, SourceFile, SourceDefault}

	// PriorityFlagEnvDefault sets Flag > Env > Default priority
	PriorityFlagEnvDefault = SourcePriority{SourceFlag, SourceEnv, SourceDefault}

	// PriorityEnvFlagDefault sets Env > Flag > Default priority
	PriorityEnvFlagDefault = SourcePriority{SourceEnv, SourceFlag, SourceDefault}

	// PriorityFileEnvFlagDefault sets File > Env > Flag > Default priority
	PriorityFileEnvFlagDefault = SourcePriority{SourceFile, SourceEnv, SourceFlag, SourceDefault}

	// PriorityDefaultOnly uses only Default values
	PriorityDefaultOnly = SourcePriority{SourceDefault}
)

// parseBool reads a boolean, whatever its source: true, 1 and yes are true,
// false, 0 and no are false, in any letter case
func parseBool(raw string) (bool, error) {
	switch strings.ToLower(raw) {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	default:
		return false, fmt.Errorf("invalid bool: %s (use true/1/yes or false/0/no)", raw)
	}
}

// parseDuration reads a duration, whatever its source: the format of
// time.ParseDuration, or a number of days such as "7d"
func parseDuration(raw string) (time.Duration, error) {
	if before, ok := strings.CutSuffix(raw, "d"); ok {
		if days, err := strconv.ParseFloat(before, 64); err == nil {
			v, err := time.ParseDuration(fmt.Sprintf("%.0fh", days*24))
			if err != nil {
				return 0, fmt.Errorf("invalid duration: %s", raw)
			}
			return v, nil
		}
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid duration: %s (use format like 15m, 1h, 7d)", raw)
	}
	return v, nil
}

// parseValue parses a string value into the expected type
func parseValue(raw string, valueType ValueType, delimiter string) (any, error) {
	if raw == "" {
		return nil, nil
	}

	switch valueType {
	case TypeString:
		return raw, nil

	case TypeInt64:
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid int64: %s", raw)
		}
		return v, nil

	case TypeFloat64:
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid float64: %s", raw)
		}
		return v, nil

	case TypeBool:
		v, err := parseBool(raw)
		if err != nil {
			return nil, err
		}
		return v, nil

	case TypeDuration:
		v, err := parseDuration(raw)
		if err != nil {
			return nil, err
		}
		return v, nil

	case TypeStringSlice, TypeInt64Slice:
		return parseSlice([]string{raw}, valueType, delimiter)

	default:
		return nil, fmt.Errorf("unknown type: %v", valueType)
	}
}

// parseSlice builds a []string or []int64 from items, splitting each of them by
// delimiter and trimming the parts. An empty delimiter keeps each item as it is.
// Empty parts are dropped, and items that are all empty give no value.
func parseSlice(items []string, valueType ValueType, delimiter string) (any, error) {
	if strings.Join(items, "") == "" {
		return nil, nil
	}

	parts := make([]string, 0, len(items))
	for _, item := range items {
		if delimiter == "" {
			if item != "" {
				parts = append(parts, item)
			}
			continue
		}
		for part := range strings.SplitSeq(item, delimiter) {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				parts = append(parts, trimmed)
			}
		}
	}

	if valueType == TypeStringSlice {
		return parts, nil
	}

	numbers := make([]int64, 0, len(parts))
	for _, part := range parts {
		v, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid int64 in array: %s", part)
		}
		numbers = append(numbers, v)
	}
	return numbers, nil
}
