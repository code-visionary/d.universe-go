package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

type openAPISpec struct {
	OpenAPI    string                    `yaml:"openapi"`
	Paths      map[string]map[string]any `yaml:"paths"`
	Components openAPIComponents         `yaml:"components"`
}

type openAPIComponents struct {
	Schemas map[string]*openAPISchema `yaml:"schemas"`
}

type openAPISchema struct {
	Ref                  string                    `yaml:"$ref"`
	Type                 any                       `yaml:"type"` // string or []any
	Format               string                    `yaml:"format"`
	Description          string                    `yaml:"description"`
	Enum                 []any                     `yaml:"enum"`
	Required             []string                  `yaml:"required"`
	Properties           map[string]*openAPISchema `yaml:"properties"`
	Items                *openAPISchema            `yaml:"items"`
	OneOf                []*openAPISchema          `yaml:"oneOf"`
	AnyOf                []*openAPISchema          `yaml:"anyOf"`
	AdditionalProperties any                       `yaml:"additionalProperties"`
	ReadOnly             bool                      `yaml:"readOnly"`
	Nullable             bool                      `yaml:"nullable"`
}

var statusErrorKeyRe = regexp.MustCompile(`\b[45]\d\d\s+([A-Z][A-Z0-9_]{3,})\b`)

var commonInitialisms = map[string]string{
	"api":   "API",
	"cep":   "CEP",
	"cest":  "CEST",
	"cnpj":  "CNPJ",
	"cpf":   "CPF",
	"csv":   "CSV",
	"cta":   "CTA",
	"gtin":  "GTIN",
	"h3":    "H3",
	"html":  "HTML",
	"http":  "HTTP",
	"https": "HTTPS",
	"ibge":  "IBGE",
	"id":    "ID",
	"ids":   "IDs",
	"ip":    "IP",
	"iso":   "ISO",
	"json":  "JSON",
	"jwk":   "JWK",
	"jwks":  "JWKS",
	"ncm":   "NCM",
	"nfe":   "NFe",
	"oauth": "OAuth",
	"pix":   "PIX",
	"sku":   "SKU",
	"skus":  "SKUs",
	"sms":   "SMS",
	"ttl":   "TTL",
	"uri":   "URI",
	"url":   "URL",
	"urls":  "URLs",
	"utc":   "UTC",
	"uuid":  "UUID",
	"uuids": "UUIDs",
	"xml":   "XML",
}

func generateOpenAPITypes(specPath string) ([]byte, error) {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return nil, fmt.Errorf("read spec %s: %w", specPath, err)
	}

	var spec openAPISpec
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return nil, fmt.Errorf("unmarshal yaml %s: %w", specPath, err)
	}

	if len(spec.Components.Schemas) == 0 {
		return nil, fmt.Errorf("spec %s has no components.schemas", specPath)
	}

	schemaNames := make([]string, 0, len(spec.Components.Schemas))
	for name := range spec.Components.Schemas {
		schemaNames = append(schemaNames, name)
	}
	sort.Strings(schemaNames)

	var body bytes.Buffer
	usesTime := false

	// Emit typed ErrorKey constants extracted from spec.
	errorKeys := collectErrorKeys(raw, &spec)
	body.WriteString("// ErrorKey identifies a stable machine-readable error code returned by the d. Universe API.\n")
	body.WriteString("type ErrorKey string\n\n")
	if len(errorKeys) > 0 {
		body.WriteString("// Typed ErrorKey constants extracted from spec/dapp-api-universe.yml.\n")
		body.WriteString("const (\n")
		for _, k := range errorKeys {
			constName := "ErrorKey" + toExportedIdent(k)
			fmt.Fprintf(&body, "\t%s ErrorKey = %q\n", constName, k)
		}
		body.WriteString(")\n\n")
	}

	// Emit every component schema deterministically.
	for _, name := range schemaNames {
		if name == "ErrorKey" {
			// Already emitted as the typed ErrorKey above.
			continue
		}
		s := spec.Components.Schemas[name]
		if s == nil {
			continue
		}

		goName := toSchemaTypeName(name)
		writeDocComment(&body, goName, s.Description)

		primaryType, _ := extractSchemaType(s.Type)
		switch {
		case primaryType == "object" || len(s.Properties) > 0 || s.AdditionalProperties != nil:
			if len(s.Properties) == 0 && s.AdditionalProperties != nil {
				valType, tUsed := resolveAdditionalProperties(s.AdditionalProperties)
				if tUsed {
					usesTime = true
				}
				if valType == "" {
					fmt.Fprintf(&body, "type %s struct{}\n\n", goName)
				} else {
					fmt.Fprintf(&body, "type %s map[string]%s\n\n", goName, valType)
				}
				continue
			}

			propNames := make([]string, 0, len(s.Properties))
			for p := range s.Properties {
				if p == "$schema" {
					continue
				}
				propNames = append(propNames, p)
			}
			sort.Strings(propNames)

			if len(propNames) == 0 {
				fmt.Fprintf(&body, "type %s struct{}\n\n", goName)
				continue
			}

			reqSet := make(map[string]bool, len(s.Required))
			for _, r := range s.Required {
				reqSet[r] = true
			}

			fmt.Fprintf(&body, "type %s struct {\n", goName)
			usedFieldNames := make(map[string]int, len(propNames))
			for _, propName := range propNames {
				ps := s.Properties[propName]
				required := reqSet[propName]
				fieldName := uniqueFieldName(toExportedIdent(propName), usedFieldNames)
				goType, tUsed := resolveGoType(ps, required)
				if tUsed {
					usesTime = true
				}
				if ps != nil && ps.Description != "" {
					writeFieldDocComment(&body, fieldName, ps.Description)
				}
				tag := propName
				if !required {
					tag += ",omitempty"
				}
				fmt.Fprintf(&body, "\t%s %s `json:%q`\n", fieldName, goType, tag)
			}
			body.WriteString("}\n\n")
		default:
			goType, tUsed := resolveGoType(s, true)
			if tUsed {
				usesTime = true
			}
			fmt.Fprintf(&body, "type %s %s\n\n", goName, goType)
		}
	}

	var out bytes.Buffer
	out.WriteString("// Code generated by tools/gen from spec/dapp-api-universe.yml. DO NOT EDIT.\n\n")
	out.WriteString("package api\n\n")
	if usesTime {
		out.WriteString("import \"time\"\n\n")
	}
	out.Write(body.Bytes())

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt openapi output: %w\n--- source ---\n%s", err, out.String())
	}
	return formatted, nil
}

func collectErrorKeys(rawYAML []byte, spec *openAPISpec) []string {
	keySet := make(map[string]struct{})

	// 1. If the spec defines an explicit ErrorKey enum schema, include all its values.
	if ek, ok := spec.Components.Schemas["ErrorKey"]; ok && ek != nil {
		for _, v := range ek.Enum {
			if s, ok := v.(string); ok && s != "" {
				keySet[s] = struct{}{}
			}
		}
	}

	// 2. Include enum keys from *Error component schemas (e.g., AdminHubAgendaError.key).
	for name, s := range spec.Components.Schemas {
		if s == nil || !strings.HasSuffix(name, "Error") {
			continue
		}
		if keyProp, ok := s.Properties["key"]; ok && keyProp != nil {
			for _, v := range keyProp.Enum {
				if ks, ok := v.(string); ok && ks != "" {
					keySet[ks] = struct{}{}
				}
			}
		}
	}

	// 3. Extract documented "<4xx|5xx> <ERROR_KEY>" tokens from the OpenAPI spec text.
	for _, m := range statusErrorKeyRe.FindAllSubmatch(rawYAML, -1) {
		if len(m) == 2 {
			keySet[string(m[1])] = struct{}{}
		}
	}

	// 4. Include RFC 6749 OAuth token error codes documented on POST /oauth/token.
	if _, ok := spec.Paths["/oauth/token"]; ok {
		for _, oauthKey := range []string{
			"invalid_client",
			"invalid_request",
			"invalid_scope",
			"unsupported_grant_type",
		} {
			keySet[oauthKey] = struct{}{}
		}
	}

	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func resolveGoType(s *openAPISchema, required bool) (string, bool) {
	if s == nil {
		return "any", false
	}

	// Reference to a named component schema.
	if s.Ref != "" {
		refType := refBaseName(s.Ref)
		if !required || s.Nullable {
			return "*" + refType, false
		}
		return refType, false
	}

	// OpenAPI 3.1 nullable union: oneOf / anyOf with [{...}, {type: "null"}].
	variants := s.OneOf
	if len(variants) == 0 {
		variants = s.AnyOf
	}
	if len(variants) > 0 {
		var nonNull []*openAPISchema
		hasNull := false
		for _, v := range variants {
			if v == nil {
				continue
			}
			pt, _ := extractSchemaType(v.Type)
			if pt == "null" && v.Ref == "" {
				hasNull = true
				continue
			}
			nonNull = append(nonNull, v)
		}
		if len(nonNull) == 1 {
			inner, usesTime := resolveGoType(nonNull[0], true)
			if hasNull || !required {
				return wrapPointerIfNeeded(inner), usesTime
			}
			return inner, usesTime
		}
		return "any", false
	}

	primaryType, nullable := extractSchemaType(s.Type)
	if s.Nullable {
		nullable = true
	}

	usesTime := false
	var base string
	switch primaryType {
	case "string":
		if s.Format == "date-time" {
			base = "time.Time"
			usesTime = true
		} else {
			base = "string"
		}
	case "integer":
		if s.Format == "int32" {
			base = "int32"
		} else {
			base = "int64"
		}
	case "number":
		base = "float64"
	case "boolean":
		base = "bool"
	case "array":
		elemType, elemTime := resolveGoType(s.Items, true)
		if elemTime {
			usesTime = true
		}
		// Slices are naturally nillable in Go; avoid *[]T.
		return "[]" + elemType, usesTime
	case "object":
		if s.AdditionalProperties != nil {
			valType, valTime := resolveAdditionalProperties(s.AdditionalProperties)
			if valTime {
				usesTime = true
			}
			if valType != "" {
				return "map[string]" + valType, usesTime
			}
		}
		return "map[string]any", false
	case "":
		return "any", false
	default:
		return "any", false
	}

	if nullable || !required {
		return wrapPointerIfNeeded(base), usesTime
	}
	return base, usesTime
}

func resolveAdditionalProperties(ap any) (string, bool) {
	switch v := ap.(type) {
	case bool:
		if v {
			return "any", false
		}
		return "", false
	case map[string]any:
		if len(v) == 0 {
			return "any", false
		}
		encoded, err := yaml.Marshal(v)
		if err != nil {
			return "any", false
		}
		var sub openAPISchema
		if err := yaml.Unmarshal(encoded, &sub); err != nil {
			return "any", false
		}
		return resolveGoType(&sub, true)
	default:
		return "any", false
	}
}

func extractSchemaType(t any) (string, bool) {
	switch v := t.(type) {
	case string:
		return v, false
	case []any:
		var primary string
		nullable := false
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				continue
			}
			if s == "null" {
				nullable = true
				continue
			}
			if primary == "" {
				primary = s
			}
		}
		return primary, nullable
	default:
		return "", false
	}
}

func wrapPointerIfNeeded(goType string) string {
	if goType == "any" ||
		strings.HasPrefix(goType, "*") ||
		strings.HasPrefix(goType, "[]") ||
		strings.HasPrefix(goType, "map[") {
		return goType
	}
	return "*" + goType
}

func refBaseName(ref string) string {
	idx := strings.LastIndex(ref, "/")
	if idx >= 0 {
		ref = ref[idx+1:]
	}
	return toSchemaTypeName(ref)
}

func toSchemaTypeName(name string) string {
	// Schema names in dapp-api-universe.yml are already clean PascalCase identifiers.
	cleaned := strings.TrimSpace(name)
	if cleaned == "" {
		return "Anonymous"
	}
	if isValidGoIdent(cleaned) && unicode.IsUpper(rune(cleaned[0])) {
		return cleaned
	}
	return toExportedIdent(cleaned)
}

func isValidGoIdent(s string) bool {
	for i, r := range s {
		if i == 0 && !unicode.IsLetter(r) && r != '_' {
			return false
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return s != ""
}

func toExportedIdent(raw string) string {
	words := splitWords(raw)
	if len(words) == 0 {
		return "Field"
	}
	var b strings.Builder
	for _, w := range words {
		lower := strings.ToLower(w)
		if init, ok := commonInitialisms[lower]; ok {
			b.WriteString(init)
			continue
		}
		runes := []rune(lower)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	res := b.String()
	if res == "" || unicode.IsDigit(rune(res[0])) {
		return "Field" + res
	}
	return res
}

func splitWords(s string) []string {
	var words []string
	var cur []rune
	runes := []rune(s)

	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}

	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if len(cur) > 0 {
			prev := cur[len(cur)-1]
			// Split camelCase boundary: lower/digit -> upper.
			if (unicode.IsLower(prev) || unicode.IsDigit(prev)) && unicode.IsUpper(r) {
				flush()
			} else if unicode.IsUpper(prev) && unicode.IsUpper(r) && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
				// Split acronym boundary: e.g. HTTPServer -> HTTP + Server.
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return words
}

func uniqueFieldName(base string, used map[string]int) string {
	count := used[base]
	used[base] = count + 1
	if count == 0 {
		return base
	}
	return fmt.Sprintf("%s%d", base, count+1)
}

func writeDocComment(buf *bytes.Buffer, name, desc string) {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return
	}
	lines := strings.Split(desc, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 {
			if strings.HasPrefix(line, name+" ") {
				fmt.Fprintf(buf, "// %s\n", line)
			} else {
				fmt.Fprintf(buf, "// %s: %s\n", name, line)
			}
		} else if line == "" {
			buf.WriteString("//\n")
		} else {
			fmt.Fprintf(buf, "// %s\n", line)
		}
	}
}

func writeFieldDocComment(buf *bytes.Buffer, name, desc string) {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return
	}
	lines := strings.Split(desc, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 {
			fmt.Fprintf(buf, "\t// %s: %s\n", name, line)
		} else if line == "" {
			buf.WriteString("\t//\n")
		} else {
			fmt.Fprintf(buf, "\t// %s\n", line)
		}
	}
}
