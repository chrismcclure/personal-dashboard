package traceability

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var (
	headingRE = regexp.MustCompile(`^(#{2,4}) ([A-Z][A-Z0-9]*-[0-9]{3})\s*$`)
	metaRE    = regexp.MustCompile(`^- ([A-Za-z-]+):\s*(.*)$`)
	idRE      = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[0-9]{3}$`)
	implRE    = regexp.MustCompile(`(?:^|[^A-Za-z])` + "Implements" + `:\s*(.*)$`)
	verRE     = regexp.MustCompile(`(?:^|[^A-Za-z])` + "Verifies" + `:\s*(.*)$`)
	specRE    = regexp.MustCompile(`(?:^|[^A-Za-z])` + "Spec" + `:\s*(\S+)\s*$`)
)

// Options selects which files define requirements.
type Options struct {
	// SpecPaths are files or directories, relative to Root, that contain
	// requirement records. Directories are walked for .md files.
	SpecPaths []string
}

// DefaultOptions is the repository convention.
func DefaultOptions() Options {
	return Options{SpecPaths: []string{
		"docs/specs",
		"docs/testing.md",
		"docs/security.md",
	}}
}

// Parse reads requirements and annotations under root.
func Parse(root string, opts Options) (Result, error) {
	var result Result
	specFiles, err := specFileSet(root, opts.SpecPaths)
	if err != nil {
		return Result{}, err
	}
	for _, rel := range specFiles {
		reqs, issues, err := parseRequirementFile(root, rel)
		if err != nil {
			return Result{}, err
		}
		result.Requirements = append(result.Requirements, reqs...)
		result.Issues = append(result.Issues, issues...)
	}
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if rel != "." && excludedDir(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if !annotationFile(rel) || excludedFile(rel) {
			return nil
		}
		refs, issues, err := parseAnnotations(root, rel)
		if err != nil {
			return err
		}
		result.References = append(result.References, refs...)
		result.Issues = append(result.Issues, issues...)
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func specFileSet(root string, paths []string) ([]string, error) {
	var files []string
	for _, rel := range paths {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, filepath.ToSlash(rel))
			continue
		}
		err = filepath.WalkDir(abs, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if strings.EqualFold(filepath.Ext(path), ".md") {
				got, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				files = append(files, filepath.ToSlash(got))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

func parseRequirementFile(root, rel string) ([]Requirement, []Issue, error) {
	lines, err := readLines(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, nil, err
	}
	var reqs []Requirement
	var issues []Issue
	fenced := false
	for i := 0; i < len(lines); i++ {
		if fenceToggle(lines[i]) {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		match := headingRE.FindStringSubmatch(lines[i])
		if match == nil {
			continue
		}
		level := len(match[1])
		req := Requirement{ID: match[2], File: rel, Line: i + 1}
		var statement []string
		var keys []string
		j := i + 1
		for ; j < len(lines); j++ {
			if fenceToggle(lines[j]) {
				break
			}
			if next := headingRE.FindStringSubmatch(lines[j]); next != nil && len(next[1]) <= level {
				break
			}
			if strings.HasPrefix(lines[j], "#") && headingDepth(lines[j]) > 0 && headingDepth(lines[j]) <= level {
				break
			}
			meta := metaRE.FindStringSubmatch(strings.TrimRight(lines[j], " \t"))
			if meta != nil && len(statement) == 0 {
				keys = append(keys, meta[1])
				applyMeta(&req, meta[1], strings.TrimSpace(meta[2]), &issues, rel, j+1)
				continue
			}
			if strings.TrimSpace(lines[j]) == "" && len(statement) == 0 {
				continue
			}
			if strings.TrimSpace(lines[j]) == "" {
				break
			}
			statement = append(statement, strings.TrimSpace(lines[j]))
		}
		req.Statement = strings.Join(statement, " ")
		validateRecord(&req, keys, &issues)
		reqs = append(reqs, req)
		i = j - 1
	}
	return reqs, issues, nil
}

func headingDepth(line string) int {
	if !strings.HasPrefix(line, "#") {
		return 0
	}
	n := 0
	for _, r := range line {
		if r != '#' {
			break
		}
		n++
	}
	if n == 0 || n > 6 || !strings.HasPrefix(strings.TrimLeft(line, "#"), " ") && line != strings.Repeat("#", n) {
		if len(line) > n && line[n] != ' ' {
			return 0
		}
	}
	return n
}

func applyMeta(req *Requirement, key, value string, issues *[]Issue, file string, line int) {
	switch key {
	case "Status":
		req.Status = Status(value)
	case "Verification":
		req.Verification = Method(value)
	case "Scope":
		req.Scope = Scope(value)
	case "Replaced-by":
		req.ReplacedBy = value
	case "Implementation":
		if value == "not-applicable" {
			req.ImplementationNA = true
		} else {
			*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: file, Line: line, Message: "Implementation must be not-applicable or omitted"})
		}
	case "Implementation-rationale":
		req.ImplementationRationale = value
	case "Verification-link":
		if value == "not-applicable" {
			req.VerificationNA = true
		} else {
			*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: file, Line: line, Message: "Verification-link must be not-applicable or omitted"})
		}
	case "Verification-rationale":
		req.VerificationRationale = value
	default:
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: file, Line: line, Message: "unknown requirement field " + key})
	}
}

func validateRecord(req *Requirement, keys []string, issues *[]Issue) {
	seen := map[string]int{}
	for _, key := range keys {
		seen[key]++
		if seen[key] > 1 {
			*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "repeated field " + key})
		}
	}
	if req.Status != StatusProposed && req.Status != StatusActive && req.Status != StatusRetired {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "status must be proposed, active, or retired"})
	}
	if req.Verification != MethodTest && req.Verification != MethodCheck && req.Verification != MethodManual {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "verification must be automated test, automated check, or manual review"})
	}
	if req.Scope != ScopeDelivered && req.Scope != ScopeDeferred {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "scope must be delivered or deferred"})
	}
	if strings.TrimSpace(req.Statement) == "" {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "requirement statement is empty"})
	}
	if req.Status == StatusRetired && req.ReplacedBy == "" {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "a retired requirement needs Replaced-by"})
	}
	if req.ReplacedBy != "" && !idRE.MatchString(req.ReplacedBy) {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "Replaced-by is not a requirement ID"})
	}
	if req.ImplementationNA && strings.TrimSpace(req.ImplementationRationale) == "" {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "not-applicable implementation needs Implementation-rationale"})
	}
	if req.VerificationNA && strings.TrimSpace(req.VerificationRationale) == "" {
		*issues = append(*issues, Issue{Fail: true, Kind: "malformed", ID: req.ID, File: req.File, Line: req.Line, Message: "not-applicable verification needs Verification-rationale"})
	}
}

func parseAnnotations(root, rel string) ([]Reference, []Issue, error) {
	lines, err := readLines(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, nil, err
	}
	var refs []Reference
	var issues []Issue
	fenced := false
	for i := 0; i < len(lines); i++ {
		if strings.EqualFold(filepath.Ext(rel), ".md") && fenceToggle(lines[i]) {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		impl := implRE.FindStringSubmatch(lines[i])
		ver := verRE.FindStringSubmatch(lines[i])
		if impl != nil && ver != nil {
			issues = append(issues, Issue{Fail: true, Kind: "malformed", File: rel, Line: i + 1, Message: "a line cannot both implement and verify"})
			continue
		}
		var kind, raw string
		if impl != nil {
			kind, raw = "implementation", impl[1]
		} else if ver != nil {
			kind, raw = "verification", ver[1]
		} else {
			continue
		}
		ids, ok := parseIDList(raw)
		if !ok {
			issues = append(issues, Issue{Fail: true, Kind: "malformed", File: rel, Line: i + 1, Message: "annotation must list requirement IDs separated by commas"})
			continue
		}
		ref := Reference{Kind: kind, IDs: ids, File: rel, Line: i + 1}
		if i+1 < len(lines) {
			if spec := specRE.FindStringSubmatch(lines[i+1]); spec != nil && implRE.FindStringSubmatch(lines[i+1]) == nil && verRE.FindStringSubmatch(lines[i+1]) == nil {
				ref.Spec = spec[1]
			}
		}
		if spec := specRE.FindStringSubmatch(lines[i]); spec != nil {
			ref.Spec = spec[1]
		}
		refs = append(refs, ref)
	}
	return refs, issues, nil
}

func parseIDList(raw string) ([]string, bool) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(raw, "-->")
	raw = strings.TrimSuffix(raw, "*/")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false
	}
	parts := strings.Split(raw, ",")
	ids := make([]string, 0, len(parts))
	for _, part := range parts {
		id := strings.TrimSpace(part)
		if !idRE.MatchString(id) {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

func fenceToggle(line string) bool {
	trim := strings.TrimSpace(line)
	return strings.HasPrefix(trim, "```")
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func excludedDir(rel string) bool {
	base := filepath.Base(rel)
	switch base {
	case ".git", "node_modules", "vendor", "testdata", "examples", "bin":
		return true
	}
	return strings.HasPrefix(rel, "internal/web/staticfiles")
}

func excludedFile(rel string) bool {
	base := filepath.Base(rel)
	if strings.HasSuffix(base, "_templ.go") {
		return true
	}
	if rel == "docs/traceability/report.md" {
		return true
	}
	return false
}

func annotationFile(rel string) bool {
	base := filepath.Base(rel)
	switch base {
	case "Dockerfile", ".gitignore", "compose.yaml", "compose.yml":
		return true
	}
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".go", ".templ", ".css", ".sql", ".yml", ".yaml", ".sh", ".md":
		return true
	default:
		return false
	}
}

// authoritativeSpec reports whether path may appear in a Spec annotation.
func authoritativeSpec(rel string, specFiles map[string]bool) bool {
	rel = filepath.ToSlash(rel)
	if specFiles[rel] {
		return true
	}
	if rel == "docs/testing.md" || rel == "docs/security.md" {
		return true
	}
	return strings.HasPrefix(rel, "docs/specs/") && strings.HasSuffix(rel, ".md")
}

func validSpecPath(rel string) bool {
	if rel == "" || filepath.IsAbs(rel) {
		return false
	}
	if strings.Contains(rel, "\\") {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if part == ".." || part == "" || strings.ContainsFunc(part, unicode.IsSpace) {
			return false
		}
	}
	return true
}
