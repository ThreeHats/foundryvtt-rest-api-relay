// Runs in the relay's isolated game tab. Foundry loads its modules after the
// document starts, and can replace the PIXI application on scene changes.
(() => {
  if (window !== window.top || !/\/game\/?$/.test(location.pathname)) return;

  const apply = scene => {
    const app = scene?.app;
    const ticker = app?.ticker;
    if (!ticker || typeof ticker.remove !== "function" || typeof app.render !== "function") return;
    if (ticker === globalThis.PIXI?.Ticker?.shared || ticker === globalThis.PIXI?.Ticker?.system) return;

    // Scene captures call renderer.render explicitly. Keep the renderer,
    // ticker and all other listeners running, including socket-driven updates.
    ticker.remove(app.render, app);
    if (!ticker.maxFPS || ticker.maxFPS > 10) ticker.maxFPS = 10;
  };

  function install() {
    const hooks = globalThis.Hooks;
    if (typeof hooks?.on !== "function") return false;
    hooks.on("canvasReady", apply);
    if (globalThis.canvas?.ready) apply(globalThis.canvas);
    return true;
  }

  document.addEventListener("DOMContentLoaded", () => {
    const style = document.createElement("style");
    style.textContent = "#pause, #pause * {animation: none !important}";
    document.head.append(style);
    if (install()) return;
    let attempts = 0;
    const timer = setInterval(() => {
      if (install() || ++attempts >= 120) clearInterval(timer);
    }, 500);
  }, {once: true});
})();
