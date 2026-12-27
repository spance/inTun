package prompt

import (
	"fmt"
	"strings"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
)

// View renders the current challenge without exposing secret text.
func (a Model) View(width int) components.ModalView {
	current := a.current
	if current == nil {
		return components.ModalView{}
	}

	if current.Type == session.AuthRequestHostKey {
		body := []string{"Unknown host key"}
		if pending := len(a.inbox); pending > 0 {
			body = append(body, fmt.Sprintf("%d more auth request(s) queued", pending))
		}
		return components.RenderModalSpec(width, components.ModalSpec{
			Title:    "Auth Required",
			Severity: components.ModalDanger,
			Body:     body,
			Fields: []components.ModalField{
				{Label: "Host", Value: current.Host},
				{Label: "Fingerprint", Value: current.Fingerprint},
			},
			Actions: []components.ModalAction{
				{Key: "A", Label: "Accept"},
				{Key: "R", Label: "Reject"},
			},
			Width: 76,
		})
	}

	attempt := current.RetryCount + 1
	mask := strings.Repeat("*", len([]rune(a.input)))
	promptLabel := "Password required"
	if current.Type == session.AuthRequestPassphrase {
		promptLabel = "Private key passphrase required"
	} else if current.Question != "" {
		promptLabel = components.SafeInline(current.Question)
	}
	body := []string{fmt.Sprintf("%s  attempt %d/3", promptLabel, attempt)}
	if pending := len(a.inbox); pending > 0 {
		body = append(body, fmt.Sprintf("%d more auth request(s) queued", pending))
	}
	return components.RenderModalSpec(width, components.ModalSpec{
		Title:    "Auth Required",
		Severity: components.ModalDanger,
		Body:     body,
		Fields: []components.ModalField{
			{Label: "Host", Value: current.Host},
			{Label: "Secret", Value: "[" + mask + "]"},
		},
		Actions: []components.ModalAction{
			{Key: "Enter", Label: "Submit"},
			{Key: "Esc", Label: "Cancel"},
		},
		Width: min(64, width-8),
	})
}
