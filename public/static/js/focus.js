"use strict";

(() => {
  const root = document.documentElement;
  const defaults = { face: "flip", glow: "amber", scene: "espresso", sound: "off", hour12: false, seconds: false, focusMinutes: 25, shortMinutes: 5, longMinutes: 15, rounds: 4, auto: false, chime: true, view: "home", todo: true };
  const limits = { focusMinutes: 180, shortMinutes: 60, longMinutes: 120, rounds: 8 };
  const names = { focus: "Focus", short: "Short break", long: "Long break" };

  function read(key, fallback) {
    try { return JSON.parse(localStorage.getItem(key)) ?? fallback; } catch { return fallback; }
  }
  function write(key, value) {
    try { localStorage.setItem(key, JSON.stringify(value)); } catch {}
  }

  let options = { ...defaults, ...read("arete-focus-options", {}) };
  function dress() {
    root.dataset.scene = options.scene;
    root.dataset.glow = options.glow;
    root.dataset.face = options.face;
    root.dataset.view = options.view;
  }
  const wide = matchMedia("(min-width: 64rem)");
  root.dataset.todo = wide.matches && options.todo ? "open" : "closed";
  dress();

  document.addEventListener("DOMContentLoaded", () => {
    const $ = (id) => document.getElementById(id);
    const face = $("face"), label = $("focus-label"), note = $("focus-note"), settings = $("focus-settings"), form = settings.querySelector("form");
    const still = matchMedia("(prefers-reduced-motion: reduce)");
    const lengthOf = (phase) => options[`${phase}Minutes`] * 60000;
    const fresh = (phase, round) => ({ id: crypto.randomUUID(), phase, round, left: lengthOf(phase), length: lengthOf(phase), endsAt: 0, started: 0 });
    let timer = { ...fresh("focus", 0), label: "", ...read("arete-focus-timer", {}) };
    let today = Number(document.body.dataset.today);
    let sending = false;

    const keep = () => write("arete-focus-timer", timer);
    const running = () => timer.endsAt > 0;
    const left = () => running() ? Math.max(0, timer.endsAt - Date.now()) : timer.left;

    const bars = { a: "M9 2H47L51 6L45 12H11L5 6Z", b: "M52 8L46 14V43L51 48L54 45V10Z", c: "M51 52L46 57V86L52 92L54 90V55Z", d: "M11 88H45L51 94L47 98H9L5 94Z", e: "M5 52L10 57V86L4 92L2 90V55Z", f: "M4 8L10 14V43L5 48L2 45V10Z", g: "M11 45H45L50 50L45 55H11L6 50Z" };
    const lit = ["abcdef", "bc", "abged", "abgcd", "fgbc", "afgcd", "afgedc", "abc", "abcdefg", "abcdfg"];

    function digit() {
      const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
      svg.setAttribute("viewBox", "0 0 56 100");
      svg.classList.add("led");
      for (const [name, d] of Object.entries(bars)) {
        const path = document.createElementNS(svg.namespaceURI, "path");
        path.setAttribute("d", d);
        path.dataset.bar = name;
        svg.append(path);
      }
      return svg;
    }
    function light(box, text) {
      if (box.dataset.shown === text) return;
      box.dataset.shown = text;
      while (box.children.length < text.length) box.append(digit());
      while (box.children.length > text.length) box.lastChild.remove();
      [...text].forEach((n, i) => box.children[i].querySelectorAll("path").forEach((p) => p.classList.toggle("on", lit[n].includes(p.dataset.bar))));
    }
    function spell(box, text) {
      if (box.dataset.shown === text) return;
      box.dataset.shown = text;
      box.replaceChildren(...[...text].map((n) => {
        const cell = document.createElement("i");
        cell.textContent = n;
        return cell;
      }));
    }
    function half(kind, text) {
      const box = document.createElement("span"), inner = document.createElement("span");
      box.className = `flip-half flip-${kind}`;
      inner.textContent = text;
      box.append(inner);
      return box;
    }
    function flip(card, text) {
      const old = card.dataset.shown;
      if (old === text) return;
      card.dataset.shown = text;
      const quick = !old || old.length !== text.length || still.matches || document.hidden;
      card.replaceChildren(half("top", text), half("bottom", quick ? text : old));
      if (quick) return;
      const falling = half("top", old), landing = half("bottom", text);
      falling.classList.add("flip-leaf");
      landing.classList.add("flip-leaf");
      card.append(falling, landing);
      falling.animate([{ transform: "rotateX(0)" }, { transform: "rotateX(-90deg)" }], { duration: 220, easing: "ease-in", fill: "forwards" });
      landing.animate([{ transform: "rotateX(90deg)" }, { transform: "rotateX(0)" }], { duration: 220, delay: 220, easing: "ease-out", fill: "both" }).onfinish = () => {
        if (landing.isConnected) card.replaceChildren(half("top", text), half("bottom", text));
      };
    }
    function draw(groups) {
      const shape = `${options.face} ${groups.length}`;
      if (face.dataset.shape !== shape) {
        face.dataset.shape = shape;
        face.replaceChildren(...groups.flatMap((_, i) => {
          const box = document.createElement("span");
          box.className = "face-group";
          if (i === 0) return [box];
          const colon = document.createElement("span");
          colon.className = "face-colon";
          return [colon, box];
        }));
      }
      face.classList.toggle("face-long", groups.join("").length > 4);
      face.querySelectorAll(".face-group").forEach((box, i) => {
        if (options.face === "flip") flip(box, groups[i]);
        else if (options.face === "digital") light(box, groups[i]);
        else spell(box, groups[i]);
      });
    }

    const two = (n) => String(n).padStart(2, "0");
    function clockText(now) {
      const hour = options.hour12 ? now.getHours() % 12 || 12 : now.getHours();
      const groups = [options.face === "flip" ? two(hour) : String(hour), two(now.getMinutes())];
      return options.seconds ? [...groups, two(now.getSeconds())] : groups;
    }
    function timerText() {
      const s = Math.ceil(left() / 1000);
      return [two(Math.floor(s / 60)), two(s % 60)];
    }

    function matched() {
      const wanted = label.value.trim();
      return wanted && [...$("focus-tasks").options].find((o) => o.value === wanted);
    }

    let minute = "";
    function render() {
      const now = new Date(), timing = options.view === "focus";
      draw(timing ? timerText() : clockText(now));
      const spoken = timing ? `${Math.ceil(left() / 60000)} minutes left` : now.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
      if (spoken !== minute) $("face-text").textContent = minute = spoken;
      const date = now.toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" });
      if ($("focus-date").textContent !== date) $("focus-date").textContent = date;
      document.querySelectorAll(".face-week li").forEach((li, i) => li.classList.toggle("on", i === (now.getDay() + 6) % 7));
      light($("face-minutes"), String(Math.floor(today / 60)));
      light($("face-month"), String(now.getMonth() + 1));
      light($("face-day"), String(now.getDate()));
      document.title = running() ? `${timerText().join(":")} ${names[timer.phase]} · ARETÉ` : "Focus · ARETÉ";
    }
    function press() {
      root.dataset.running = String(running());
      $("focus-start").textContent = running() ? "Pause" : timer.started ? "Carry on" : "Start";
      document.querySelectorAll("[data-phase]").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.phase === timer.phase)));
      document.querySelectorAll("[data-view-button]").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.viewButton === options.view)));
      const rounds = $("focus-rounds");
      rounds.replaceChildren(...Array.from({ length: options.rounds }, (_, i) => {
        const dot = document.createElement("i");
        dot.classList.toggle("on", i < timer.round);
        return dot;
      }));
      rounds.setAttribute("aria-label", `${timer.round} of ${options.rounds} sessions finished before a long break`);
      $("focus-tick").hidden = !matched();
      awake();
      render();
    }

    let lock = null, asking = false;
    async function awake() {
      const want = !document.hidden && (running() || options.view === "ambient");
      if (!want) { lock?.release(); lock = null; return; }
      if (lock || asking || !navigator.wakeLock) return;
      asking = true;
      try {
        lock = await navigator.wakeLock.request("screen");
        lock.addEventListener("release", () => { lock = null; });
      } catch {}
      asking = false;
    }

    async function send() {
      if (sending) return;
      sending = true;
      let failed = false;
      while (!failed) {
        const [next] = read("arete-focus-unsent", []);
        if (!next) break;
        try {
          const res = await fetch("/focus/sessions", { method: "POST", headers: { Accept: "application/json" }, body: new URLSearchParams(next) });
          const reply = await res.json();
          if (!res.ok && res.status !== 422) throw new Error("not saved");
          write("arete-focus-unsent", read("arete-focus-unsent", []).filter((s) => s.id !== next.id));
          if (res.ok) { today = reply.today; note.textContent = `Saved. ${Math.floor(today / 60)} minutes focused today.`; }
          else note.textContent = reply.message;
        } catch {
          failed = true;
          note.textContent = "That session is kept on this device and will be saved when you’re back online.";
        }
      }
      sending = false;
      render();
    }
    function log(spent) {
      const seconds = Math.min(14400, Math.round(spent / 1000));
      if (timer.phase !== "focus" || seconds < 60) return;
      const session = { id: timer.id, label: timer.label, task_id: timer.task || "", started: new Date(timer.started).toISOString().replace(/\.\d+Z$/, "Z"), seconds };
      const unsent = read("arete-focus-unsent", []);
      if (!unsent.some((s) => s.id === session.id)) write("arete-focus-unsent", [...unsent, session]);
      send();
    }

    function move(phase, round) {
      timer = { ...fresh(phase, round), label: timer.label, task: timer.task };
      keep();
      press();
    }
    function following(counted) {
      if (timer.phase !== "focus") return ["focus", timer.phase === "long" ? 0 : timer.round];
      const round = timer.round + (counted ? 1 : 0);
      return round >= options.rounds ? ["long", round] : ["short", round];
    }
    function start() {
      sound.wake();
      timer.started ||= Date.now();
      timer.endsAt = Date.now() + timer.left;
      note.textContent = "";
      keep();
      press();
      sound.play();
    }
    function pause() {
      timer.left = left();
      timer.endsAt = 0;
      keep();
      press();
      sound.play();
    }
    function toggle() {
      if (options.view !== "focus") show("focus");
      if (running()) pause(); else start();
    }
    function leave(phase, round) {
      log(timer.length - left());
      move(phase, round);
      sound.play();
    }
    function finish() {
      const late = Date.now() - timer.endsAt, was = timer.phase;
      log(timer.length);
      move(...following(true));
      if (late < 60000) {
        if (options.chime) sound.chime();
        if (options.auto) start();
      }
      if (was !== "focus") note.textContent = "Break’s over. Ready when you are.";
      else if (!note.textContent) note.textContent = "Well done. Time to rest.";
      sound.play();
    }

    const sound = (() => {
      let context, source, gain, playing = "";
      function wake() {
        context ??= new AudioContext();
        if (context.state === "suspended") context.resume();
      }
      function noise(kind) {
        const size = context.sampleRate * 6, fade = context.sampleRate / 2, raw = new Float32Array(size + fade);
        let low = 0;
        for (let i = 0; i < raw.length; i++) {
          const white = Math.random() * 2 - 1;
          low = (low + 0.02 * white) / 1.02;
          raw[i] = kind === "hum" ? low * 3 : white * 0.12 + low * 1.2;
        }
        const buffer = context.createBuffer(1, size, context.sampleRate), data = buffer.getChannelData(0);
        for (let i = 0; i < size; i++) data[i] = i < fade ? raw[i] * Math.sqrt(i / fade) + raw[size + i] * Math.sqrt(1 - i / fade) : raw[i];
        return buffer;
      }
      let on = false;
      function play() {
        const want = on && options.sound !== "off" ? options.sound : "";
        $("focus-sound").setAttribute("aria-pressed", String(Boolean(want)));
        if (want === playing) return;
        playing = want;
        if (source) {
          gain.gain.setTargetAtTime(0, context.currentTime, 0.2);
          source.stop(context.currentTime + 1.2);
          source = null;
        }
        if (!want) return;
        wake();
        const filter = context.createBiquadFilter();
        filter.type = "lowpass";
        filter.frequency.value = want === "hum" ? 420 : 5200;
        gain = context.createGain();
        gain.gain.value = 0;
        gain.gain.setTargetAtTime(want === "hum" ? 0.5 : 0.35, context.currentTime, 0.6);
        source = context.createBufferSource();
        source.buffer = noise(want);
        source.loop = true;
        source.connect(filter).connect(gain).connect(context.destination);
        source.start();
      }
      function chime() {
        wake();
        [523.25, 659.25, 783.99].forEach((pitch, i) => {
          const at = context.currentTime + i * 0.35, tone = context.createOscillator(), volume = context.createGain();
          tone.frequency.value = pitch;
          volume.gain.setValueAtTime(0, at);
          volume.gain.linearRampToValueAtTime(0.2, at + 0.02);
          volume.gain.exponentialRampToValueAtTime(0.001, at + 1.8);
          tone.connect(volume).connect(context.destination);
          tone.start(at);
          tone.stop(at + 2);
        });
      }
      function flick() {
        if (options.sound === "off") { options.sound = "rain"; write("arete-focus-options", options); on = true; fill(); }
        else on = !on;
        play();
      }
      function pick() { on = options.sound !== "off"; play(); }
      return { wake, play, chime, flick, pick };
    })();

    function show(view) {
      options.view = view;
      write("arete-focus-options", options);
      dress();
      press();
    }
    function fill() {
      for (const field of form.elements) {
        if (field.type === "radio") field.checked = options[field.name] === field.value;
        else if (field.type === "checkbox") field.checked = options[field.name];
        else if (field.name) field.value = options[field.name];
      }
    }
    form.addEventListener("change", ({ target }) => {
      const { name } = target;
      if (target.type === "checkbox") options[name] = target.checked;
      else if (target.type === "radio") options[name] = target.value;
      else options[name] = Math.min(limits[name], Math.max(1, Math.round(Number(target.value)) || defaults[name]));
      write("arete-focus-options", options);
      if (name in limits && !timer.started) timer = { ...timer, left: lengthOf(timer.phase), length: lengthOf(timer.phase) };
      if (name === "rounds") timer.round = Math.min(timer.round, options.rounds);
      keep();
      fill();
      dress();
      press();
      if (name === "sound") sound.pick();
    });
    settings.addEventListener("click", (e) => { if (e.target === settings) settings.close(); });

    label.value = timer.label;
    label.addEventListener("input", () => {
      timer.label = label.value.trim();
      timer.task = matched()?.dataset.id || "";
      keep();
      $("focus-tick").hidden = !matched();
    });
    const list = $("focus-todo-list"), adding = $("focus-add"), told = $("focus-todo-note");
    async function post(path, fields) {
      const res = await fetch(path, { method: "POST", headers: { "HX-Request": "true" }, body: new URLSearchParams(fields) });
      if (!res.ok) throw new Error(res.status === 422 ? await res.text() : "");
      return decodeURIComponent(res.headers.get("X-Notice") || "Saved.");
    }
    async function relist() {
      const res = await fetch("/focus/tasks");
      if (!res.ok) throw new Error("");
      list.innerHTML = await res.text();
      press();
    }
    async function change(action, failed) {
      try { told.textContent = await action(); } catch (e) { told.textContent = e.message && !(e instanceof TypeError) ? e.message : failed; return false; }
      try { await relist(); } catch { told.textContent += " Reload to see the latest list."; }
      return true;
    }
    function todo(open) {
      root.dataset.todo = open ? "open" : "closed";
      $("focus-todo-open").setAttribute("aria-expanded", String(open));
      if (wide.matches) { options.todo = open; write("arete-focus-options", options); }
    }
    todo(root.dataset.todo === "open");
    wide.addEventListener("change", () => todo(wide.matches && options.todo));
    $("focus-todo-open").addEventListener("click", () => {
      const open = options.view === "ambient" || root.dataset.todo !== "open";
      if (options.view === "ambient") show("home");
      todo(open);
      if (open) $("focus-todo").focus();
    });
    const hide = () => { todo(false); $("focus-todo-open").focus(); };
    $("focus-todo-close").addEventListener("click", hide);
    $("focus-todo").addEventListener("keydown", (e) => { if (e.key === "Escape") hide(); });
    adding.addEventListener("submit", async (e) => {
      e.preventDefault();
      const button = adding.querySelector("button");
      if (button.disabled) return;
      button.disabled = true;
      if (await change(() => post("/tasks", new FormData(adding)), "That wasn’t added. Check your connection and try again.")) adding.reset();
      button.disabled = false;
    });
    list.addEventListener("change", async ({ target }) => {
      if (!target.dataset.tick) return;
      target.disabled = true;
      const saved = await change(() => post(`/tasks/${target.dataset.tick}/done`, { done: target.checked ? "1" : "0" }), "That wasn’t saved. Check your connection and try again.");
      if (!saved) target.checked = !target.checked;
      target.disabled = false;
    });
    list.addEventListener("click", ({ target }) => {
      if (!target.dataset.focusOn) return;
      label.value = target.dataset.focusOn;
      label.dispatchEvent(new Event("input"));
      if (!wide.matches) todo(false);
      show("focus");
      $("focus-start").focus();
    });
    $("focus-tick").addEventListener("click", async () => {
      const task = matched();
      if (!task) return;
      try {
        note.textContent = await post(`/tasks/${task.dataset.id}/done`, { done: "1" });
        task.remove();
        $("focus-tick").hidden = true;
        relist().catch(() => {});
      } catch {
        note.textContent = "That task couldn’t be ticked off. Try again.";
      }
    });

    $("focus-start").addEventListener("click", toggle);
    $("focus-reset").addEventListener("click", () => leave(timer.phase, timer.round));
    $("focus-skip").addEventListener("click", () => leave(...following(false)));
    $("focus-sound").addEventListener("click", () => sound.flick());
    $("focus-settings-open").addEventListener("click", () => settings.showModal());
    document.querySelectorAll("[data-phase]").forEach((b) => b.addEventListener("click", () => { if (b.dataset.phase !== timer.phase) leave(b.dataset.phase, timer.round); }));
    document.querySelectorAll("[data-view-button]").forEach((b) => b.addEventListener("click", () => show(b.dataset.viewButton)));

    const full = $("focus-full");
    full.hidden = !document.fullscreenEnabled;
    const stretch = () => document.fullscreenElement ? document.exitFullscreen() : root.requestFullscreen();
    full.addEventListener("click", stretch);
    document.addEventListener("fullscreenchange", () => { full.textContent = document.fullscreenElement ? "Exit full screen" : "Full screen"; });

    document.addEventListener("keydown", (e) => {
      if (settings.open || e.ctrlKey || e.metaKey || e.altKey || e.repeat || e.target.closest("input, button, a")) return;
      if (e.code === "Space") { e.preventDefault(); toggle(); }
      if (e.key.toLowerCase() === "f" && document.fullscreenEnabled) stretch();
    });

    let idle;
    function stir() {
      root.classList.remove("focus-idle");
      clearTimeout(idle);
      idle = setTimeout(() => root.classList.add("focus-idle"), 4000);
    }
    ["pointermove", "pointerdown", "keydown", "focusin"].forEach((name) => document.addEventListener(name, stir));
    stir();

    window.addEventListener("storage", (e) => {
      if (e.key === "arete-focus-timer") { timer = { ...timer, ...read(e.key, {}) }; if (document.activeElement !== label) label.value = timer.label; press(); }
      if (e.key === "arete-focus-options") { options = { ...defaults, ...read(e.key, {}), view: options.view }; fill(); dress(); press(); }
    });
    window.addEventListener("online", send);
    document.addEventListener("visibilitychange", () => { tick(); awake(); });

    function tick() {
      if (running() && Date.now() >= timer.endsAt) {
        const other = read("arete-focus-timer", timer);
        if (other.id !== timer.id) { timer = { ...timer, ...other }; press(); }
        else finish();
      }
      render();
    }
    new Worker("/static/js/focus-tick.js").addEventListener("message", tick);
    fill();
    press();
    tick();
    if (read("arete-focus-unsent", []).length) send();
  });
})();
