package template

import (
	"regexp"
	"strconv"
	"strings"

	"aether/internal/color"
)

var placeholderPattern = regexp.MustCompile(`\{(\w+)(?:\.(strip|rgb|rgbs|hsls|yaru|rgba)(?::(\d*\.?\d+))?)?\}`)

type placeholder struct {
	start, end int
	key, form  string
	alpha      float64
}

// Compiled is an immutable template that can be rendered concurrently.
type Compiled struct {
	source string
	fields []placeholder
}

// Compile parses the supported placeholder syntax once, preserving literals.
func Compile(source string) Compiled {
	compiled := Compiled{source: source}
	for _, match := range placeholderPattern.FindAllStringSubmatchIndex(source, -1) {
		field := placeholder{start: match[0], end: match[1], key: source[match[2]:match[3]], alpha: 1}
		if match[4] >= 0 {
			field.form = source[match[4]:match[5]]
		}
		if match[6] >= 0 {
			if field.form != "rgba" {
				continue
			}
			if alpha, err := strconv.ParseFloat(source[match[6]:match[7]], 64); err == nil {
				field.alpha = alpha
			}
		}
		compiled.fields = append(compiled.fields, field)
	}
	return compiled
}

// Render substitutes known fields, leaving unknown fields alone.
func (c Compiled) Render(variables map[string]string) string {
	if len(c.fields) == 0 {
		return c.source
	}
	var result strings.Builder
	result.Grow(len(c.source))
	offset := 0
	for _, field := range c.fields {
		result.WriteString(c.source[offset:field.start])
		if value, exists := variables[field.key]; exists {
			result.WriteString(field.format(value))
		} else {
			result.WriteString(c.source[field.start:field.end])
		}
		offset = field.end
	}
	result.WriteString(c.source[offset:])
	return result.String()
}

func (p placeholder) format(value string) string {
	if p.form == "strip" {
		return strings.Replace(value, "#", "", 1)
	}
	if strings.HasPrefix(value, "#") {
		switch p.form {
		case "rgb":
			return color.HexToRGBString(value)
		case "rgbs":
			return color.HexToRGBSpaceString(value)
		case "hsls":
			return color.HexToHSLSpaceString(value)
		case "rgba":
			return color.HexToRGBA(value, p.alpha)
		case "yaru":
			return color.HexToYaruTheme(value)
		}
	}
	return value
}
