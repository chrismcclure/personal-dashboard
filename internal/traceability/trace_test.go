package traceability

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidMapping(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": req("CORE-001", "active", "automated test", "delivered", "The service answers.") + "\n" +
			req("CORE-002", "active", "manual review", "delivered", "The port is local."),
		"internal/app.go":             impl("CORE-001", "docs/specs/sample.md") + "func Serve() {}\n",
		"internal/app_test.go":        verify("CORE-001") + "func TestServe(t *testing.T) {}\n",
		"docs/verification/manual.md": htmlVerify("CORE-002") + "\nSteps: read the compose file. Expected: the port is 127.0.0.1.\n",
		"compose.yaml":                hashImpl("CORE-002", "docs/specs/sample.md"),
	})
	result := mustCheck(t, root)
	if result.Failing() {
		t.Fatalf("issues: %+v", result.Issues)
	}
	if len(result.Requirements) != 2 || len(result.References) != 4 {
		t.Fatalf("reqs %d refs %d", len(result.Requirements), len(result.References))
	}
}

func TestMultipleIDsOnOneAnnotation(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": req("BD-004", "active", "automated test", "delivered", "Forecasts stay forecasts.") + "\n" +
			req("BD-005", "active", "automated test", "delivered", "A linked actual counts once."),
		"internal/project.go":      impl("BD-004, BD-005", "docs/specs/sample.md") + "func Project() {}\n",
		"internal/project_test.go": verify("BD-004, BD-005") + "func TestProject(t *testing.T) {}\n",
	})
	result := mustCheck(t, root)
	if result.Failing() {
		t.Fatalf("issues: %+v", result.Issues)
	}
	report := Report(result, "docs/traceability/report.md")
	if !strings.Contains(report, "internal/project.go:1") || !strings.Contains(report, "BD-004") || !strings.Contains(report, "BD-005") {
		t.Fatalf("report missing shared annotation:\n%s", report)
	}
	if !strings.Contains(report, "does not mean the check passed") {
		t.Fatal("report omitted the disclaimer that a link is not a pass result")
	}
}

func TestDuplicateIDs(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/a.md":      req("CORE-001", "active", "automated test", "delivered", "First."),
		"docs/specs/b.md":      req("CORE-001", "active", "automated test", "delivered", "Second."),
		"internal/app.go":      impl("CORE-001", "") + "func F() {}\n",
		"internal/app_test.go": verify("CORE-001") + "func TestF(t *testing.T) {}\n",
	})
	result := mustCheck(t, root)
	if !hasKind(result, "duplicate", true) {
		t.Fatalf("issues: %+v", result.Issues)
	}
}

func TestUnknownReference(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": req("CORE-001", "active", "automated test", "delivered", "Known."),
		"internal/app.go":      impl("CORE-001, NOPE-999", "") + "func F() {}\n",
		"internal/app_test.go": verify("CORE-001") + "func TestF(t *testing.T) {}\n",
	})
	result := mustCheck(t, root)
	if !hasKind(result, "unknown", true) {
		t.Fatalf("issues: %+v", result.Issues)
	}
}

func TestMalformedAnnotationAndRecord(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": "### CORE-001\n\n- Status: maybe\n- Verification: guess\n- Scope: later\n\nBroken record.\n\n" +
			req("CORE-002", "active", "automated test", "delivered", "Needs a link."),
		"internal/app.go": impl("everything", "") + "func F() {}\n",
	})
	result := mustCheck(t, root)
	if !hasKind(result, "malformed", true) {
		t.Fatalf("issues: %+v", result.Issues)
	}
}

func TestRetiredRequirementRejectsLiveReferences(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": req("WIDGET-009", "retired", "manual review", "delivered", "The first type is a Note.") +
			"\n- Replaced-by: WIDGET-001\n\n" +
			req("WIDGET-001", "active", "automated test", "delivered", "The first type is Burndown."),
		"internal/app.go":      impl("WIDGET-009", "") + "func F() {}\n" + impl("WIDGET-001", "") + "func G() {}\n",
		"internal/app_test.go": verify("WIDGET-001") + "func TestG(t *testing.T) {}\n",
	})
	// Replaced-by must be inside the record, before the statement. Rebuild that file.
	writeFile(t, root, "docs/specs/sample.md", ""+
		"### WIDGET-009\n\n- Status: retired\n- Verification: manual review\n- Scope: delivered\n- Replaced-by: WIDGET-001\n\nThe first type is a Note.\n\n"+
		req("WIDGET-001", "active", "automated test", "delivered", "The first type is Burndown."))
	result := mustCheck(t, root)
	if !hasKind(result, "retired", true) {
		t.Fatalf("issues: %+v", result.Issues)
	}
}

func TestMissingLinksFailOnlyWhenDelivered(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": req("CORE-001", "active", "automated test", "delivered", "Must be linked.") + "\n" +
			req("CORE-011", "active", "automated test", "deferred", "Planned for a later increment."),
	})
	result := mustCheck(t, root)
	if !hasID(result, "missing-implementation", "CORE-001", true) || !hasID(result, "missing-verification", "CORE-001", true) {
		t.Fatalf("delivered gaps: %+v", result.Issues)
	}
	if !hasID(result, "missing-implementation", "CORE-011", false) {
		t.Fatalf("deferred gap should be reported and not failing: %+v", result.Issues)
	}
	if !result.Failing() {
		t.Fatal("delivered gap did not fail the check")
	}
}

func TestProposedAndNotApplicableDoNotFail(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": "" +
			"### CORE-020\n\n- Status: proposed\n- Verification: manual review\n- Scope: deferred\n\nAn idea, not a commitment.\n\n" +
			"### SEC-002\n\n- Status: active\n- Verification: manual review\n- Scope: delivered\n- Implementation: not-applicable\n- Implementation-rationale: The product omits authentication, so there is no module.\n\nThe application has no authentication.\n",
		"docs/verification/manual.md": htmlVerify("SEC-002") + "\nSteps: search for an auth route. Expected: none.\n",
	})
	result := mustCheck(t, root)
	if result.Failing() {
		t.Fatalf("issues: %+v", result.Issues)
	}
	report := Report(result, "docs/traceability/report.md")
	if !strings.Contains(report, "## Proposed") || !strings.Contains(report, "does not mean the requirement is implemented") {
		t.Fatalf("proposed section:\n%s", report)
	}
	if !strings.Contains(report, "not applicable") {
		t.Fatal("missing not-applicable rationale")
	}
}

func TestNotApplicableWithoutRationaleIsMalformed(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": "### SEC-002\n\n- Status: active\n- Verification: manual review\n- Scope: delivered\n- Implementation: not-applicable\n\nNo module.\n",
	})
	result := mustCheck(t, root)
	if !hasKind(result, "malformed", true) {
		t.Fatalf("issues: %+v", result.Issues)
	}
}

func TestExcludedGeneratedFileIsIgnored(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md":        req("CORE-001", "active", "automated test", "delivered", "Linked for real."),
		"internal/app.go":             impl("CORE-001", "") + "func F() {}\n",
		"internal/app_test.go":        verify("CORE-001") + "func TestF(t *testing.T) {}\n",
		"ui/page_templ.go":            impl("GHOST-001", "") + "func Generated() {}\n",
		"docs/traceability/report.md": "### GHOST-002\n\n- Status: active\n- Verification: automated test\n- Scope: delivered\n\nShould not be parsed.\n\n" + impl("GHOST-003", ""),
		"examples/demo.go":            impl("GHOST-004", "") + "func Demo() {}\n",
	})
	result := mustCheck(t, root)
	if result.Failing() {
		t.Fatalf("excluded files were scanned: %+v", result.Issues)
	}
	for _, req := range result.Requirements {
		if strings.HasPrefix(req.ID, "GHOST") {
			t.Fatalf("generated report defined %s", req.ID)
		}
	}
}

func TestInvalidSpecPath(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": req("CORE-001", "active", "automated test", "delivered", "Linked."),
		"internal/app.go":      impl("CORE-001", "../secrets.md") + "func F() {}\n",
		"internal/app_test.go": verify("CORE-001") + "func TestF(t *testing.T) {}\n",
	})
	result := mustCheck(t, root)
	if !hasKind(result, "spec-path", true) {
		t.Fatalf("issues: %+v", result.Issues)
	}
}

func TestFencedExamplesAreNotRequirements(t *testing.T) {
	root := fixture(t, map[string]string{
		"docs/specs/sample.md": "```\n### FAKE-001\n```\n\n" + req("CORE-001", "active", "automated test", "delivered", "Real."),
		"docs/traceability.md": "```\n" + impl("FAKE-001", "") + "```\n",
		"internal/app.go":      impl("CORE-001", "docs/specs/sample.md") + "func F() {}\n",
		"internal/app_test.go": verify("CORE-001") + "func TestF(t *testing.T) {}\n",
	})
	result := mustCheck(t, root)
	if result.Failing() {
		t.Fatalf("fenced example was parsed: %+v", result.Issues)
	}
}

func mustCheck(t *testing.T, root string) Result {
	t.Helper()
	result, err := Check(root, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func hasKind(result Result, kind string, fail bool) bool {
	for _, issue := range result.Issues {
		if issue.Kind == kind && issue.Fail == fail {
			return true
		}
	}
	return false
}

func hasID(result Result, kind, id string, fail bool) bool {
	for _, issue := range result.Issues {
		if issue.Kind == kind && issue.ID == id && issue.Fail == fail {
			return true
		}
	}
	return false
}

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	if _, ok := files["docs/testing.md"]; !ok {
		files["docs/testing.md"] = "# Testing\n"
	}
	if _, ok := files["docs/security.md"]; !ok {
		files["docs/security.md"] = "# Security\n"
	}
	for name, body := range files {
		writeFile(t, root, name, body)
	}
	return root
}

func writeFile(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func req(id, status, verification, scope, statement string) string {
	return "### " + id + "\n\n- Status: " + status + "\n- Verification: " + verification + "\n- Scope: " + scope + "\n\n" + statement + "\n"
}

func impl(ids, spec string) string {
	body := "// " + "Implements" + ": " + ids + "\n"
	if spec != "" {
		body += "// " + "Spec" + ": " + spec + "\n"
	}
	return body
}

func verify(ids string) string {
	return "// " + "Verifies" + ": " + ids + "\n"
}

func htmlVerify(ids string) string {
	return "<!-- " + "Verifies" + ": " + ids + " -->\n"
}

func hashImpl(ids, spec string) string {
	body := "# " + "Implements" + ": " + ids + "\n"
	if spec != "" {
		body += "# " + "Spec" + ": " + spec + "\n"
	}
	return body
}
