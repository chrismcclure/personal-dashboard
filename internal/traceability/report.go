package traceability

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Report renders a Markdown traceability report.
// Links are relative to the report file so they resolve inside the repository.
// The report does not claim that a linked test passed.
func Report(result Result, reportFile string) string {
	var b strings.Builder
	b.WriteString("# Traceability report\n\n")
	b.WriteString("Generated from requirement records and `Implements` / `Verifies` annotations. ")
	b.WriteString("A link means the reference exists. It does not mean the check passed, and a complete mapping does not prove the requirement is satisfied.\n\n")
	b.WriteString("Execution evidence stays in `docs/plans/`. This report does not record pass or fail results.\n\n")

	counts := map[Status]int{}
	for _, req := range result.Requirements {
		counts[req.Status]++
	}
	fmt.Fprintf(&b, "Requirements: %d active, %d proposed, %d retired.\n\n", counts[StatusActive], counts[StatusProposed], counts[StatusRetired])

	impl, ver := indexRefs(result)
	writeSection(&b, "Delivered", result, impl, ver, reportFile, func(req Requirement) bool {
		return req.Status == StatusActive && req.Scope == ScopeDelivered
	})
	writeSection(&b, "Deferred", result, impl, ver, reportFile, func(req Requirement) bool {
		return req.Status == StatusActive && req.Scope == ScopeDeferred
	})
	b.WriteString("## Proposed\n\n")
	b.WriteString("These records are not accepted behavior. An ID or a reference does not mean the requirement is implemented.\n\n")
	writeMatching(&b, result, impl, ver, reportFile, func(req Requirement) bool { return req.Status == StatusProposed })
	b.WriteString("## Retired\n\n")
	writeMatching(&b, result, impl, ver, reportFile, func(req Requirement) bool { return req.Status == StatusRetired })

	b.WriteString("## Issues\n\n")
	if len(result.Issues) == 0 {
		b.WriteString("No issues.\n")
		return b.String()
	}
	issues := append([]Issue(nil), result.Issues...)
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Fail != issues[j].Fail {
			return issues[i].Fail
		}
		if issues[i].ID != issues[j].ID {
			return issues[i].ID < issues[j].ID
		}
		return issues[i].Message < issues[j].Message
	})
	for _, issue := range issues {
		level := "report"
		if issue.Fail {
			level = "fail"
		}
		where := ""
		if issue.File != "" {
			where = " (" + link(reportFile, issue.File, issue.Line) + ")"
		}
		id := issue.ID
		if id == "" {
			id = issue.Kind
		}
		fmt.Fprintf(&b, "- %s %s: %s%s\n", level, id, issue.Message, where)
	}
	return b.String()
}

func writeSection(b *strings.Builder, title string, result Result, impl, ver map[string][]Reference, reportFile string, match func(Requirement) bool) {
	fmt.Fprintf(b, "## %s\n\n", title)
	writeMatching(b, result, impl, ver, reportFile, match)
}

func writeMatching(b *strings.Builder, result Result, impl, ver map[string][]Reference, reportFile string, match func(Requirement) bool) {
	var reqs []Requirement
	for _, req := range result.Requirements {
		if match(req) {
			reqs = append(reqs, req)
		}
	}
	if len(reqs) == 0 {
		b.WriteString("None.\n\n")
		return
	}
	sort.Slice(reqs, func(i, j int) bool { return reqs[i].ID < reqs[j].ID })
	for _, req := range reqs {
		fmt.Fprintf(b, "### %s\n\n", req.ID)
		fmt.Fprintf(b, "%s\n\n", req.Statement)
		fmt.Fprintf(b, "- Status: %s\n", req.Status)
		fmt.Fprintf(b, "- Scope: %s\n", req.Scope)
		fmt.Fprintf(b, "- Verification method: %s\n", req.Verification)
		fmt.Fprintf(b, "- Specification: %s\n", link(reportFile, req.File, req.Line))
		if req.ReplacedBy != "" {
			fmt.Fprintf(b, "- Replaced by: %s\n", req.ReplacedBy)
		}
		if req.ImplementationNA {
			fmt.Fprintf(b, "- Implementation: not applicable. %s\n", req.ImplementationRationale)
		} else {
			fmt.Fprintf(b, "- Implementation: %s\n", formatRefs(impl[req.ID], reportFile))
		}
		if req.VerificationNA {
			fmt.Fprintf(b, "- Verification: not applicable. %s\n", req.VerificationRationale)
		} else {
			fmt.Fprintf(b, "- Verification: %s\n", formatRefs(ver[req.ID], reportFile))
		}
		b.WriteString("\n")
	}
}

func indexRefs(result Result) (map[string][]Reference, map[string][]Reference) {
	impl := map[string][]Reference{}
	ver := map[string][]Reference{}
	for _, ref := range result.References {
		for _, id := range ref.IDs {
			if ref.Kind == "implementation" {
				impl[id] = append(impl[id], ref)
			} else {
				ver[id] = append(ver[id], ref)
			}
		}
	}
	return impl, ver
}

func formatRefs(refs []Reference, reportFile string) string {
	if len(refs) == 0 {
		return "none"
	}
	seen := map[string]bool{}
	var parts []string
	for _, ref := range refs {
		key := fmt.Sprintf("%s:%d", ref.File, ref.Line)
		if seen[key] {
			continue
		}
		seen[key] = true
		parts = append(parts, link(reportFile, ref.File, ref.Line))
	}
	sort.Strings(parts)
	return strings.Join(parts, ", ")
}

func link(from, target string, line int) string {
	href, err := filepath.Rel(filepath.Dir(from), target)
	if err != nil {
		href = target
	}
	href = filepath.ToSlash(href)
	if line > 0 {
		return fmt.Sprintf("[%s:%d](%s)", target, line, href)
	}
	return fmt.Sprintf("[%s](%s)", target, href)
}
