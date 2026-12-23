package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spance/intun/internal/sftp"
)

func syncConfirmation(plan sftp.PlanSummary) ModalSpec {
	source, destination, direction := "LOCAL", "REMOTE", "UPLOAD"
	if plan.Direction == sftp.SyncDownload {
		source, destination, direction = "REMOTE", "LOCAL", "DOWNLOAD"
	}
	spec := ModalSpec{
		Title:    "Confirm Directory Sync",
		Severity: ModalWarning,
		Body:     []string{source + " -> " + destination + "  " + direction},
		Fields: []ModalField{
			{Label: "SOURCE", Value: source + "  " + plan.Source},
			{Label: "DESTINATION", Value: destination + "  " + plan.Target},
		},
		Actions: []ModalAction{{Key: "Enter", Label: "Confirm"}, {Key: "Esc", Label: "Cancel"}},
	}
	if !plan.Recursive {
		spec.Title = "Confirm Overwrite"
		spec.Body = append(spec.Body, "OVERWRITE FILE")
	}
	if report := plan.Overwrites; report.HasOverwrites() {
		spec.Severity = ModalDanger
		spec.Actions[0].Label = "Overwrite"
		spec.Body = append(spec.Body, fmt.Sprintf("OVERWRITE: %d existing target item(s)", report.Count))
		for _, item := range report.Items {
			spec.Body = append(spec.Body, "- "+item.Path+": "+item.Kind)
		}
		if more := report.Count - len(report.Items); more > 0 {
			spec.Body = append(spec.Body, fmt.Sprintf("- ... %d more", more))
		}
	}
	if plan.Preflight.HasSkipped() {
		spec.Body = append(spec.Body, fmt.Sprintf("SKIP: %d item(s)", plan.Preflight.SkippedCount))
	}
	return spec
}

func formatTransferResult(result sftpTransferResult) string {
	direction := "upload"
	if result.request.Direction == sftp.SyncDownload {
		direction = "download"
	}
	status := "SFTP " + direction
	switch {
	case errors.Is(result.err, context.Canceled):
		return status + " cancelled"
	case result.err != nil:
		status += " failed: " + safeInline(result.err.Error())
	case result.report.HasSkipped():
		status += fmt.Sprintf(" finished with skips: %d file(s) copied", result.report.FilesCopied)
	default:
		status += " complete"
	}
	if skipped := formatSkippedReport(result.report); skipped != "" {
		status += "\n" + skipped
	}
	return fmt.Sprintf("%s\nFROM: %s\n  TO: %s", status, safeInline(result.request.Source), safeInline(result.request.Target))
}

func formatSkippedReport(report sftp.TransferReport) string {
	if !report.HasSkipped() {
		return ""
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Skipped %d item(s)", report.SkippedCount))
	for _, item := range report.Skipped {
		b.WriteString("\n- ")
		b.WriteString(safeInline(item.Path))
		b.WriteString(": ")
		b.WriteString(safeInline(item.Reason))
	}
	if remaining := report.SkippedCount - len(report.Skipped); remaining > 0 {
		b.WriteString(fmt.Sprintf("\n- ... %d more", remaining))
	}
	return b.String()
}
