package worker

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

//go:embed render_ondemand.js
var onDemandScript string

// Both a manual launch and a seeded auto-start take this path after the
// navigation guard is installed, before the tab visits Foundry.
func (m *HeadlessManager) installPageScripts(tabCtx context.Context) error {
	return chromedp.Run(tabCtx, chromedp.ActionFunc(func(ctx context.Context) error {
		if _, err := page.AddScriptToEvaluateOnNewDocument(webGLSpoof).Do(ctx); err != nil {
			return fmt.Errorf("install WebGL compatibility script: %w", err)
		}
		if m.renderOnDemand {
			if _, err := page.AddScriptToEvaluateOnNewDocument(onDemandScript).Do(ctx); err != nil {
				return fmt.Errorf("install on-demand rendering: %w", err)
			}
		}
		return nil
	}))
}
