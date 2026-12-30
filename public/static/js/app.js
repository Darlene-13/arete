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

function toast(text, back) {
  document.querySelector(".toast")?.remove();
  const box = document.createElement("div");
  box.className = "toast";
  box.setAttribute("role", "status");
  box.append(text);
  if (back) {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = "Undo";
    button.addEventListener("click", () => { box.remove(); back(); });
    box.append(button);
  }
  document.body.append(box);
  setTimeout(() => box.remove(), 8000);
}

document.addEventListener("htmx:afterRequest", (e) => {
  const row = e.detail.elt.closest?.("[data-task]");
  if (!row || !e.detail.successful) return;
  const box = row.querySelector("input[type=checkbox]");
  const from = !box.checked;
  const leaves = row.closest("[data-leaves]");
  row.dataset.started ??= String(from);
  if (leaves) row.hidden = row.dataset.started !== String(box.checked);
  toast(decodeURIComponent(e.detail.xhr.getResponseHeader("X-Notice") || "Saved."), () => {
    row.hidden = false;
    box.checked = from;
    box.dispatchEvent(new Event("change", { bubbles: true }));
  });
});

document.querySelectorAll("[data-copy]").forEach((button) => {
  if (!navigator.clipboard) return;
  button.hidden = false;
  button.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(document.getElementById(button.dataset.copy).value);
      toast("Copied.");
    } catch {
      toast("That couldn’t be copied. Select the text and copy it yourself.");
    }
  });
});

const ribbons = document.querySelectorAll("[data-ribbon]");
const pause = document.querySelector("[data-ribbon-pause]");
if (pause) startRibbons();

function startRibbons() {
  ribbons.forEach((r) => r.getAnimations().forEach((a) => {
    a.currentTime = Date.now() % Number(a.effect.getComputedTiming().duration);
  }));
  const show = (still) => {
    document.body.classList.toggle("ribbons-still", still);
    pause.textContent = still ? "Play" : "Pause";
    pause.setAttribute("aria-label", still ? "Move the words again" : "Stop the moving words");
  };
  pause.hidden = false;
  show(localStorage.getItem("ribbons") === "still");
  pause.addEventListener("click", () => {
    const still = !document.body.classList.contains("ribbons-still");
    localStorage.setItem("ribbons", still ? "still" : "moving");
    show(still);
  });
}

const rest = document.querySelector("[data-rest]");
if (rest) startRest(rest);

function startRest(bar) {
  const clock = bar.querySelector("output");
  const length = bar.querySelector("select");
  const stop = bar.querySelector("button");
  length.value = localStorage.getItem("rest-length") || "90";
  length.addEventListener("change", () => localStorage.setItem("rest-length", length.value));
  document.querySelectorAll("[data-set-form]").forEach((form) => form.addEventListener("submit", () => {
    if (length.value !== "0") sessionStorage.setItem("rest-until", String(Date.now() + Number(length.value) * 1000));
  }));
  bar.hidden = false;
  let timer;
  const show = () => {
    const until = Number(sessionStorage.getItem("rest-until"));
    const left = Math.ceil((until - Date.now()) / 1000);
    const over = until > 0 && left <= 0;
    clock.hidden = stop.hidden = !until;
    clock.textContent = over ? "Go" : `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
    if (over && !bar.classList.contains("is-over") && left > -3) navigator.vibrate?.([200, 100, 200]);
    bar.classList.toggle("is-over", over);
    if (!until || over) clearInterval(timer);
  };
  stop.addEventListener("click", () => { sessionStorage.removeItem("rest-until"); show(); });
  timer = setInterval(show, 250);
  show();
}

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
    body.set("draft", form.dataset.draft);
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
      show(dirty() ? "Writing…" : `Saved at ${reply.saved}${form.dataset.draft === "1" ? " as a draft" : ""}`);
      history.replaceState(null, "", `${form.dataset.read}/edit`);
      return true;
    }
    if (res.status === 409) {
      blocked = true;
      conflict.hidden = false;
      conflict.scrollIntoView({ block: "center" });
      show("Not saved");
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
    if (!dirty() && version.value === "0") { leaving = true; location.href = form.dataset.home; return; }
    const draft = e.submitter?.value ?? "0";
    if (form.dataset.draft !== draft) { form.dataset.draft = draft; edits++; }
    while (dirty() && !blocked) if (!(await save())) return;
    if (blocked) return;
    leaving = true;
    location.href = draft === "1" ? form.dataset.home : form.dataset.read;
  });

  addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === "s") { e.preventDefault(); save(); }
  });
  addEventListener("online", () => save());
  document.addEventListener("visibilitychange", () => { if (document.visibilityState === "hidden") save(true); });
  addEventListener("beforeunload", (e) => { if (dirty() && !leaving) e.preventDefault(); });
}
