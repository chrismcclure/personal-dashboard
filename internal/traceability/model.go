// Package traceability reads requirement records and reference comments.
// A reference means a link exists. It does not mean a test passed or that the
// requirement is semantically satisfied.
package traceability

// Status is the lifecycle of a requirement.
type Status string

const (
	StatusProposed Status = "proposed"
	StatusActive   Status = "active"
	StatusRetired  Status = "retired"
)

// Method is how a requirement is verified.
type Method string

const (
	MethodTest   Method = "automated test"
	MethodCheck  Method = "automated check"
	MethodManual Method = "manual review"
)

// Scope decides whether missing links block the integrity check.
type Scope string

const (
	ScopeDelivered Scope = "delivered"
	ScopeDeferred  Scope = "deferred"
)

// Requirement is one authoritative record.
type Requirement struct {
	ID                      string
	Status                  Status
	Verification            Method
	Scope                   Scope
	Statement               string
	ReplacedBy              string
	ImplementationNA        bool
	ImplementationRationale string
	VerificationNA          bool
	VerificationRationale   string
	File                    string
	Line                    int
}

// Reference is an Implements or Verifies annotation.
type Reference struct {
	Kind string // "implementation" or "verification"
	IDs  []string
	Spec string
	File string
	Line int
}

// Issue is one integrity or coverage finding.
type Issue struct {
	// Fail is true when the integrity check must exit non-zero.
	Fail    bool
	Kind    string
	ID      string
	Message string
	File    string
	Line    int
}

// Result is a scan of one repository.
type Result struct {
	Requirements []Requirement
	References   []Reference
	Issues       []Issue
}

// Failing reports whether the integrity check should fail.
func (r Result) Failing() bool {
	for _, issue := range r.Issues {
		if issue.Fail {
			return true
		}
	}
	return false
}
