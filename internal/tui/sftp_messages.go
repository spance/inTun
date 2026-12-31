package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/tui/components"
)

func transferLabels(request sftp.SyncRequest) (source, destination, verb string) {
	if request.Direction == sftp.SyncDownload {
		return "REMOTE", "LOCAL", "download"
	}
	return "LOCAL", "REMOTE", "upload"
}

func syncConfirmation(plan sftp.PlanSummary) components.ModalSpec {
	source, destination, direction := transferLabels(plan.SyncRequest)
	spec := components.ModalSpec{
		Title:    "Confirm Directory Sync",
		Severity: components.ModalWarning,
		Body:     []string{source + " -> " + destination + "  " + strings.ToUpper(direction)},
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
		spec.Body = append(spec.Body, "OVERWRITE: "+components.Quantity(report.Count, "existing target item"))
		for _, item := range report.Items {
			spec.Body = append(spec.Body, "- "+item.Path+": "+item.Kind)
		}
		if more := report.Count - len(report.Items); more > 0 {
			spec.Body = append(spec.Body, fmt.Sprintf("- ... %d more", more))
		}
	}
	if plan.Preflight.HasSkipped() {
		spec.Body = append(spec.Body, "SKIP: "+components.Quantity(plan.Preflight.SkippedCount, "item"))
	}
	return spec
}

func transferNotice(result sftpTransferResult) Notice {
	source, destination, verb := transferLabels(result.request)
	n := Notice{
		Title: "SFTP " + verb, Severity: components.ModalSuccess, RequireAck: true,
		Message: source + " -> " + destination,
		Fields: []components.ModalField{
			{Label: "FROM", Value: result.request.Source},
			{Label: "TO", Value: result.request.Target},
		},
	}
	switch {
	case errors.Is(result.err, context.Canceled):
		n.Title += " cancelled"
		n.Severity = components.ModalWarning
	case result.err != nil:
		n.Title += " failed"
		n.Severity = components.ModalDanger
		n.Message += "\n" + components.SafeInline(result.err.Error())
	case result.report.HasSkipped():
		n.Title += " with skips"
		n.Severity = components.ModalWarning
	default:
		n.Title += " complete"
	}
	if result.err == nil || result.report.FilesCopied > 0 {
		n.Message += "\nCopied  " + components.Quantity(result.report.FilesCopied, "file") +
			"  ·  " + components.FormatBytes(result.report.BytesCopied)
	}
	if skipped := formatSkippedReport(result.report); skipped != "" {
		n.Message += "\n" + skipped
	}
	return n
}

func formatSkippedReport(report sftp.TransferReport) string {
	if !report.HasSkipped() {
		return ""
	}
	var b strings.Builder
	b.WriteString("Skipped " + components.Quantity(report.SkippedCount, "item"))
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
