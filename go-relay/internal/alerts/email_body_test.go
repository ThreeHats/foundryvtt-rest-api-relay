package alerts

import (
	"strings"
	"testing"
	"time"
)

// TestAlertEmailBodyEscapesHTML proves that a request-set value cannot add
// markup to the alert email.
func TestAlertEmailBodyEscapesHTML(t *testing.T) {
	body := buildAlertEmailBody(Event{
		Type:      "auth_<b>fail</b>",
		Severity:  "warning",
		Message:   `<script>alert(1)</script>`,
		Details:   map[string]any{"<i>key</i>": `/x"><img src=x onerror=alert(1)>`},
		Timestamp: time.Now(),
	})

	for _, raw := range []string{"<script>", "<img", "<b>fail", "<i>key"} {
		if strings.Contains(body, raw) {
			t.Errorf("body contains unescaped %q:\n%s", raw, body)
		}
	}
	for _, escaped := range []string{
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"&lt;img src=x onerror=alert(1)&gt;",
		"auth_&lt;b&gt;fail&lt;/b&gt;",
		"&lt;i&gt;key&lt;/i&gt;",
	} {
		if !strings.Contains(body, escaped) {
			t.Errorf("body does not contain %q:\n%s", escaped, body)
		}
	}
}
