package domain

import "strings"

type Approval struct {
	Reviewer string
	Role     string
	Scope    string
	Decision string
	Reason   string
	Evidence int
	Valid    bool
}

func NewApproval(reviewer string, evidence int, reason string) Approval {
	return Approval{Reviewer: reviewer, Role: "quality-coordinator", Scope: "calibration-release", Decision: "approve", Reason: reason, Evidence: evidence, Valid: strings.TrimSpace(reviewer) != "" && evidence >= 2}
}

func (approval Approval) IsApproved() bool {
	return approval.Valid && approval.Decision == "approve"
}

func (approval Approval) IsRejected() bool {
	return approval.Decision == "reject"
}

func (approval Approval) HasReviewer() bool {
	return strings.TrimSpace(approval.Reviewer) != ""
}

func (approval Approval) HasReason() bool {
	return strings.TrimSpace(approval.Reason) != ""
}

func (approval Approval) Summary() string {
	if approval.IsApproved() {
		return "approved by " + approval.Reviewer
	}
	return "approval required"
}

func (approval Approval) CanPublish() bool {
	return approval.IsApproved() && approval.HasReviewer() && approval.Evidence >= 2
}

func (approval Approval) Normalize() Approval {
	copy := approval
	copy.Reviewer = strings.TrimSpace(copy.Reviewer)
	copy.Reason = strings.TrimSpace(copy.Reason)
	copy.Role = strings.TrimSpace(copy.Role)
	copy.Scope = strings.TrimSpace(copy.Scope)
	return copy
}

func (approval Approval) FieldsComplete() bool {
	return approval.HasReviewer() && approval.Role != "" && approval.Scope != "" && approval.Decision != ""
}

func (approval Approval) PolicyMatch(policy Policy) bool {
	return approval.Scope == "calibration-release" && policy.PolicyName != ""
}

func (approval Approval) EvidenceSufficient(policy Policy) bool {
	return approval.Evidence >= policy.MinimumEvidence
}

func (approval Approval) StatusLabel() string {
	if approval.CanPublish() {
		return "publishable"
	}
	if approval.IsRejected() {
		return "rejected"
	}
	return "pending"
}

func (approval Approval) ReviewNotes() []string {
	notes := make([]string, 0, 3)
	if !approval.HasReviewer() {
		notes = append(notes, "reviewer required")
	}
	if approval.Evidence < 2 {
		notes = append(notes, "more evidence required")
	}
	if approval.IsRejected() && !approval.HasReason() {
		notes = append(notes, "rejection reason required")
	}
	return notes
}

func (approval Approval) ReviewerRole() string {
	if approval.Role == "" {
		return "unassigned"
	}
	return approval.Role
}

func (approval Approval) ScopeLabel() string {
	if approval.Scope == "" {
		return "unknown-scope"
	}
	return approval.Scope
}

func (approval Approval) DecisionLabel() string {
	if approval.Decision == "" {
		return "pending"
	}
	return approval.Decision
}

func (approval Approval) EvidenceLabel() string {
	return "evidence-count=" + formatEvidenceCount(approval.Evidence)
}

func formatEvidenceCount(count int) string {
	if count < 0 {
		return "0"
	}
	if count < 10 {
		return string(rune('0' + count))
	}
	return "10+"
}
