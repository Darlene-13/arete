"use strict";

(() => {
  const key = "arete-theme";
  const modes = ["light", "dark", "auto"];
  const root = document.documentElement;

  function saved() {
    try { return localStorage.getItem(key); } catch { return null; }
  }

  function apply(mode) {
    root.dataset.mode = modes.includes(mode) ? mode : "auto";
    document.querySelectorAll("[data-set-mode]").forEach((b) => {
      b.setAttribute("aria-pressed", String(b.dataset.setMode === root.dataset.mode));
    });
  }

  apply(saved());
  document.addEventListener("DOMContentLoaded", () => apply(root.dataset.mode));
  window.addEventListener("storage", (e) => { if (e.key === key) apply(e.newValue); });
  document.addEventListener("click", (e) => {
    const mode = e.target.closest?.("[data-set-mode]")?.dataset.setMode;
    if (!mode) return;
    apply(mode);
    try { localStorage.setItem(key, mode); } catch {}
  });
})();
