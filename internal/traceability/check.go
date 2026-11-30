package traceability

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Check parses root and adds integrity issues.
// Missing links fail the check only for active requirements whose scope is delivered.
// Deferred and proposed requirements are reported and do not fail for missing links.
func Check(root string, opts Options) (Result, error) {
	result, err := Parse(root, opts)
	if err != nil {
		return Result{}, err
	}
	byID := map[string][]Requirement{}
	for _, req := range result.Requirements {
		byID[req.ID] = append(byID[req.ID], req)
	}
	specFiles := map[string]bool{}
	for _, req := range result.Requirements {
		specFiles[req.File] = true
	}
	for id, defs := range byID {
		if len(defs) > 1 {
			places := make([]string, 0, len(defs))
			for _, def := range defs {
				places = append(places, fmt.Sprintf("%s:%d", def.File, def.Line))
			}
			result.Issues = append(result.Issues, Issue{
				Fail: true, Kind: "duplicate", ID: id,
				Message: "requirement is defined more than once: " + strings.Join(places, ", "),
				File:    defs[0].File, Line: defs[0].Line,
			})
		}
	}
	impl := map[string]bool{}
	ver := map[string]bool{}
	for _, ref := range result.References {
		if ref.Spec != "" {
			if !validSpecPath(ref.Spec) || !authoritativeSpec(ref.Spec, specFiles) {
				result.Issues = append(result.Issues, Issue{
					Fail: true, Kind: "spec-path", File: ref.File, Line: ref.Line,
					Message: "invalid specification path " + ref.Spec,
				})
			} else if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(ref.Spec))); err != nil {
				result.Issues = append(result.Issues, Issue{
					Fail: true, Kind: "spec-path", File: ref.File, Line: ref.Line,
					Message: "specification path does not exist: " + ref.Spec,
				})
			}
		}
		for _, id := range ref.IDs {
			defs := byID[id]
			if len(defs) == 0 {
				result.Issues = append(result.Issues, Issue{
					Fail: true, Kind: "unknown", ID: id, File: ref.File, Line: ref.Line,
					Message: "reference to unknown requirement " + id,
				})
				continue
			}
			if defs[0].Status == StatusRetired {
				result.Issues = append(result.Issues, Issue{
					Fail: true, Kind: "retired", ID: id, File: ref.File, Line: ref.Line,
					Message: "live reference to retired requirement " + id,
				})
			}
			if ref.Kind == "implementation" {
				impl[id] = true
			} else {
				ver[id] = true
			}
		}
	}
	for _, req := range result.Requirements {
		if len(byID[req.ID]) != 1 {
			continue
		}
		if req.Status != StatusActive {
			continue
		}
		missingImpl := !req.ImplementationNA && !impl[req.ID]
		missingVer := !req.VerificationNA && !ver[req.ID]
		fail := req.Scope == ScopeDelivered
		if missingImpl {
			result.Issues = append(result.Issues, Issue{
				Fail: fail, Kind: "missing-implementation", ID: req.ID, File: req.File, Line: req.Line,
				Message: "no implementation reference for " + req.ID,
			})
		}
		if missingVer {
			result.Issues = append(result.Issues, Issue{
				Fail: fail, Kind: "missing-verification", ID: req.ID, File: req.File, Line: req.Line,
				Message: "no verification reference for " + req.ID,
			})
		}
	}
	return result, nil
}
