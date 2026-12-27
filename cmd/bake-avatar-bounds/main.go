package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"llmcake/data"
)

const (
	vendoredCharacters = 186
	avatarRoot         = "data/avatars"
)

var (
	idRE     = regexp.MustCompile(`"id":"([^"]+)"`)
	avatarID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

func main() {
	if err := bake(); err != nil {
		fmt.Fprintf(os.Stderr, "bake-avatar-bounds: %v\n", err)
		os.Exit(1)
	}
}

func bake() error {
	root, err := os.OpenRoot(avatarRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	raw, err := readRootFile(root, "manifest.json")
	if err != nil {
		return err
	}
	var doc struct {
		Characters []data.AvatarCharacter `json:"characters"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	if len(doc.Characters) != vendoredCharacters {
		return fmt.Errorf("manifest count %d, want %d", len(doc.Characters), vendoredCharacters)
	}
	bounds := map[string]data.AvatarBounds{}
	for _, c := range doc.Characters {
		idle, ok := c.Animations["idle"]
		if !ok || idle.Frames < 1 {
			return fmt.Errorf("%s missing idle metadata", c.ID)
		}
		if !avatarID.MatchString(c.ID) {
			return fmt.Errorf("character id %q", c.ID)
		}
		pngBytes, err := readRootFile(root, c.ID+"/idle.png")
		if err != nil {
			return fmt.Errorf("%s idle png: %w", c.ID, err)
		}
		box, err := data.MedianIdleBounds(pngBytes, idle.Frames)
		if err != nil {
			return fmt.Errorf("%s idle bounds: %w", c.ID, err)
		}
		bounds[c.ID] = box
	}
	lines := strings.Split(string(raw), "\n")
	for i, line := range lines {
		m := idRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id := m[1]
		box, ok := bounds[id]
		if !ok {
			return fmt.Errorf("missing bounds for %s", id)
		}
		next, err := rewriteCharacterLine(line, box)
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		lines[i] = next
	}
	return root.WriteFile("manifest.json", []byte(strings.Join(lines, "\n")), 0o644) // #nosec G306 -- tracked catalog file
}

func readRootFile(root *os.Root, name string) ([]byte, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func rewriteCharacterLine(line string, box data.AvatarBounds) (string, error) {
	trimmed := strings.TrimRight(line, " \t")
	comma := strings.HasSuffix(trimmed, ",")
	if comma {
		trimmed = strings.TrimSuffix(trimmed, ",")
	}
	if !strings.HasSuffix(trimmed, "}") {
		return "", fmt.Errorf("character line")
	}
	body := strings.TrimSuffix(trimmed, "}")
	body = stripField(body, "bounds")
	body = stripField(body, "bounds_source")
	body = migrateOffsets(body)
	body += `,"bounds":{"min_x":` + fmtNum(box.MinX) +
		`,"max_x":` + fmtNum(box.MaxX) +
		`,"min_y":` + fmtNum(box.MinY) +
		`,"max_y":` + fmtNum(box.MaxY) +
		`,"width_ratio":` + fmtNum(box.WidthRatio) +
		`,"height_ratio":` + fmtNum(box.HeightRatio) +
		`,"center_x":` + fmtNum(box.CenterX) +
		`},"bounds_source":"idle-median"}`
	if comma {
		body += ","
	}
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	return indent + strings.TrimLeft(body, " \t"), nil
}

func stripField(body, key string) string {
	needle := `,"` + key + `":`
	i := strings.Index(body, needle)
	if i < 0 {
		return body
	}
	rest := body[i+len(needle):]
	end := skipJSONValue(rest)
	return body[:i] + rest[end:]
}

func skipJSONValue(s string) int {
	if s == "" {
		return 0
	}
	switch s[0] {
	case '{', '[':
		open, close := s[0], byte('}')
		if s[0] == '[' {
			close = ']'
		}
		depth := 0
		for i := 0; i < len(s); i++ {
			if s[i] == open {
				depth++
			} else if s[i] == close {
				depth--
				if depth == 0 {
					return i + 1
				}
			}
		}
	case '"':
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' {
				i++
				continue
			}
			if s[i] == '"' {
				return i + 1
			}
		}
	default:
		i := 0
		for i < len(s) && s[i] != ',' && s[i] != '}' {
			i++
		}
		return i
	}
	return len(s)
}

func migrateOffsets(body string) string {
	repls := [][2]string{
		{`"head":{"x":0,"y":14}`, `"head":{"dx":0,"dy":14,"scale":1}`},
		{`"eyewear":{"x":0,"y":12}`, `"eyewear":{"dx":0,"dy":12,"scale":1}`},
		{`"neck":{"x":0,"y":8}`, `"neck":{"dx":0,"dy":8,"scale":1}`},
		{`"hand":{"x":-2,"y":4}`, `"hand":{"dx":-2,"dy":4,"scale":1}`},
		{`"feet":{"x":0,"y":-4}`, `"feet":{"dx":0,"dy":-4,"scale":1}`},
		{`"head":{"x":0,"y":16}`, `"head":{"dx":0,"dy":16,"scale":1}`},
		{`"eyewear":{"x":0,"y":14}`, `"eyewear":{"dx":0,"dy":14,"scale":1}`},
		{`"hand":{"x":-2,"y":6}`, `"hand":{"dx":-2,"dy":6,"scale":1}`},
		{`"feet":{"x":0,"y":-6}`, `"feet":{"dx":0,"dy":-6,"scale":1}`},
		{`"head":{"x":0,"y":12}`, `"head":{"dx":0,"dy":12,"scale":1}`},
		{`"eyewear":{"x":0,"y":10}`, `"eyewear":{"dx":0,"dy":10,"scale":1}`},
		{`"neck":{"x":0,"y":6}`, `"neck":{"dx":0,"dy":6,"scale":1}`},
	}
	for _, pair := range repls {
		body = strings.ReplaceAll(body, pair[0], pair[1])
	}
	return body
}

func fmtNum(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}
