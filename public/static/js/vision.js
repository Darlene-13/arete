"use strict";

const zone = document.querySelector("[data-vision]");
if (zone) startVision(zone);

function startVision(zone) {
  const form = zone.querySelector("[data-vision-files]");
  const links = zone.querySelector("[data-vision-links]");
  const button = links.querySelector("button");
  const input = form.elements.picture;
  const note = zone.querySelector("[data-vision-note]");
  const list = document.querySelector("[data-vision-list]");
  const side = 1600;
  let busy = false;
  form.querySelector("[data-vision-send]").hidden = true;
  note.textContent = "You can also drop pictures here. Add several at once if you like, one link per line.";

  async function shrink(file) {
    const picture = await createImageBitmap(file);
    const scale = Math.min(1, side / Math.max(picture.width, picture.height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.max(1, Math.round(picture.width * scale));
    canvas.height = Math.max(1, Math.round(picture.height * scale));
    const paint = canvas.getContext("2d");
    paint.fillStyle = "#fdfaf4";
    paint.fillRect(0, 0, canvas.width, canvas.height);
    paint.imageSmoothingQuality = "high";
    paint.drawImage(picture, 0, 0, canvas.width, canvas.height);
    picture.close();
    const small = await new Promise((done) => canvas.toBlob(done, "image/jpeg", 0.82));
    if (!small) throw new Error("not drawn");
    return small;
  }

  async function send(file) {
    let small;
    try { small = await shrink(file); } catch { return `“${file.name}” couldn’t be opened. Save it as a JPEG or PNG and try again.`; }
    const body = new FormData();
    body.append("picture", small, "picture.jpg");
    try {
      const res = await fetch(form.action, { method: "POST", headers: { "HX-Request": "true" }, body });
      if (res.ok) return "";
      return res.status === 422 ? await res.text() : `“${file.name}” couldn’t be saved. Try again.`;
    } catch {
      return `“${file.name}” wasn’t added. Check your connection and try again.`;
    }
  }

  async function pin(link) {
    try {
      const res = await fetch(links.action, { method: "POST", headers: { "HX-Request": "true" }, body: new URLSearchParams({ link }) });
      if (res.ok) return "";
      return res.status === 422 ? `${await res.text()} (${link})` : `${link} couldn’t be saved. Try again.`;
    } catch {
      return `${link} wasn’t added. Check your connection and try again.`;
    }
  }

  async function add(items, send) {
    if (busy || !items.length) return [];
    busy = true;
    input.disabled = button.disabled = true;
    zone.setAttribute("aria-busy", "true");
    const problems = new Set();
    const left = [];
    let added = 0;
    for (const [n, item] of items.entries()) {
      note.textContent = items.length > 1 ? `Adding ${n + 1} of ${items.length}…` : "Adding…";
      const problem = await send(item);
      if (problem) { problems.add(problem); left.push(item); }
      else added++;
    }
    const good = added === 1 ? "Added to your board." : added ? `Added ${added} pictures to your board.` : "";
    let stale = "";
    if (added) {
      try {
        const res = await fetch("/vision/pictures");
        if (!res.ok) throw new Error("not loaded");
        list.innerHTML = await res.text();
        zone.classList.remove("drop-tall");
      } catch {
        stale = "Reload to see them.";
      }
    }
    note.textContent = [good, stale, ...problems].filter(Boolean).join(" ");
    zone.removeAttribute("aria-busy");
    input.disabled = button.disabled = false;
    busy = false;
    return left;
  }

  links.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (busy) return;
    const box = links.elements.link;
    box.value = (await add([...new Set(box.value.split(/\s+/).filter(Boolean))], pin)).join("\n");
  });
  input.addEventListener("change", async () => { await add([...input.files], send); form.reset(); });
  addEventListener("beforeunload", (e) => { if (busy) e.preventDefault(); });
  addEventListener("dragover", (e) => {
    if (!e.dataTransfer?.types.includes("Files")) return;
    e.preventDefault();
    zone.classList.add("is-over");
  });
  addEventListener("dragleave", (e) => { if (!e.relatedTarget) zone.classList.remove("is-over"); });
  addEventListener("drop", (e) => {
    if (!e.dataTransfer?.files.length) return;
    e.preventDefault();
    zone.classList.remove("is-over");
    add([...e.dataTransfer.files], send);
  });
}
