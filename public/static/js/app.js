"use strict";

if ("serviceWorker" in navigator) navigator.serviceWorker.register("/sw.js");

document.addEventListener("submit", (e) => {
  const question = e.target.dataset?.confirm;
  if (question && !confirm(question)) e.preventDefault();
});

document.querySelectorAll("[data-detect-zone]").forEach((el) => {
  if (!el.value) el.value = Intl.DateTimeFormat().resolvedOptions().timeZone;
});

function say(text) {
  const p = document.createElement("p");
  p.className = "alert";
  p.textContent = text;
  document.getElementById("messages")?.replaceChildren(p);
  window.scrollTo({ top: 0 });
}

function undo(e, text) {
  const box = e.detail.elt.querySelector?.("input[type=checkbox]");
  if (box) box.checked = !box.checked;
  say(text);
}
document.addEventListener("htmx:responseError", (e) => undo(e, e.detail.xhr.responseText || "That couldn’t be saved. Try again."));
document.addEventListener("htmx:sendError", (e) => undo(e, "You seem to be offline, so that wasn’t saved."));

const editor = document.querySelector("[data-editor]");
if (editor) startEditor(editor);

function startEditor(form) {
  const state = form.querySelector("[data-save-state]");
  const conflict = form.querySelector("[data-conflict]");
  const version = form.elements.version;
  let edits = 0;
  let savedEdits = 0;
  let timer, running, overwrite = false, blocked = false, leaving = false;

  const show = (text) => { state.textContent = text; };
  const dirty = () => edits !== savedEdits;
  const later = (ms) => { clearTimeout(timer); timer = setTimeout(save, ms); };

  form.addEventListener("input", () => {
    edits++;
    if (!blocked) { show("Writing…"); later(1500); }
  });

  function save(leavingPage = false) {
    clearTimeout(timer);
    if (running) return running;
    if (!dirty() || blocked) return Promise.resolve(!dirty());
    const at = edits;
    running = send(leavingPage, at).finally(() => {
      running = undefined;
      if (edits !== at && !blocked) later(1500);
    });
    return running;
  }

  async function send(keepalive, at) {
    const body = new URLSearchParams(new FormData(form));
    if (overwrite) body.set("overwrite", "1");
    show("Saving…");
    let res, reply;
    try {
      res = await fetch(form.action, { method: "POST", body, headers: { Accept: "application/json" }, keepalive: keepalive && body.toString().length < 60000 });
      reply = await res.json();
    } catch {
      show("Not saved. Trying again…");
      later(5000);
      return false;
    }
    if (res.ok) {
      version.value = reply.version;
      savedEdits = at;
      overwrite = false;
      show(dirty() ? "Writing…" : `Saved at ${reply.saved}`);
      history.replaceState(null, "", `${form.dataset.read}/edit`);
      return true;
    }
    if (res.status === 409) {
      blocked = true;
      conflict.hidden = false;
      conflict.scrollIntoView({ block: "center" });
      show("Not saved");
    } else if (res.status === 401) {
      show("Not saved: you’ve been signed out. Sign in from another tab and this will save.");
      later(10000);
    } else if (res.status >= 500) {
      show("Not saved. Trying again…");
      later(5000);
    } else {
      show(`Not saved. ${reply.message}`);
    }
    return false;
  }

  form.querySelector("[data-keep-mine]").addEventListener("click", () => {
    blocked = false;
    overwrite = true;
    conflict.hidden = true;
    save();
  });
  form.querySelector("[data-load-other]").addEventListener("click", () => { leaving = true; });

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (!form.reportValidity()) return;
    if (!dirty() && version.value === "0") { leaving = true; location.href = "/journal"; return; }
    while (dirty() && !blocked) if (!(await save())) return;
    if (blocked) return;
    leaving = true;
    location.href = form.dataset.read;
  });

  addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === "s") { e.preventDefault(); save(); }
  });
  addEventListener("online", () => save());
  document.addEventListener("visibilitychange", () => { if (document.visibilityState === "hidden") save(true); });
  addEventListener("beforeunload", (e) => { if (dirty() && !leaving) e.preventDefault(); });
}
