package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/components"
)

func syncConfirmation(plan sftp.PlanSummary) components.ModalSpec {
	source, destination, direction := "LOCAL", "REMOTE", "UPLOAD"
	if plan.Direction == sftp.SyncDownload {
		source, destination, direction = "REMOTE", "LOCAL", "DOWNLOAD"
	}
	spec := components.ModalSpec{
		Title:    "Confirm Directory Sync",
		Severity: components.ModalWarning,
		Body:     []string{source + " -> " + destination + "  " + direction},
		Fields: []components.ModalField{
			{Label: "SOURCE", Value: source + "  " + plan.Source},
			{Label: "DESTINATION", Value: destination + "  " + plan.Target},
		},
		Actions: []components.ModalAction{{Key: "Enter", Label: "Confirm"}, {Key: "Esc", Label: "Cancel"}},
	}
	if !plan.Recursive {
		spec.Title = "Confirm Overwrite"
		spec.Body = append(spec.Body, "OVERWRITE FILE")
	}
	if report := plan.Overwrites; report.HasOverwrites() {
		spec.Severity = components.ModalDanger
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

func transferNotice(result sftpTransferResult) Notice {
	direction := "upload"
	if result.request.Direction == sftp.SyncDownload {
		direction = "download"
	}
	status := "SFTP " + direction
	switch {
	case errors.Is(result.err, context.Canceled):
		return Notice{Message: status + " cancelled", RequireAck: true}
	case result.err != nil:
		status += " failed: " + components.SafeInline(result.err.Error())
	case result.report.HasSkipped():
		status += fmt.Sprintf(" finished with skips: %d file(s) copied", result.report.FilesCopied)
	default:
		status += " complete"
	}
	if skipped := formatSkippedReport(result.report); skipped != "" {
		status += "\n" + skipped
	}
	return Notice{Message: status, RequireAck: true, Fields: []components.ModalField{
		{Label: "FROM", Value: result.request.Source},
		{Label: "TO", Value: result.request.Target},
	}}
}

func formatSkippedReport(report sftp.TransferReport) string {
	if !report.HasSkipped() {
		return ""
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Skipped %d item(s)", report.SkippedCount))
	for _, item := range report.Skipped {
		b.WriteString("\n- ")
		b.WriteString(components.SafeInline(item.Path))
		b.WriteString(": ")
		b.WriteString(components.SafeInline(item.Reason))
	}
	if remaining := report.SkippedCount - len(report.Skipped); remaining > 0 {
		b.WriteString(fmt.Sprintf("\n- ... %d more", remaining))
	}
	return b.String()
}
