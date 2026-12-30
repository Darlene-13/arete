"use strict";

const CACHE = "arete-shell-4";
const SHELL = ["/offline.html", "/static/offline.css", "/static/icons/icon.svg", "/static/fonts/bai-jamjuree-latin-400-normal.woff2", "/static/fonts/bai-jamjuree-latin-600-normal.woff2"];

self.addEventListener("install", (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(SHELL)).then(() => self.skipWaiting()));
});

self.addEventListener("activate", (e) => {
  e.waitUntil(caches.keys().then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k)))).then(() => self.clients.claim()));
});

self.addEventListener("fetch", (e) => {
  const { request } = e;
  if (request.mode === "navigate" && request.method === "GET") {
    e.respondWith(fetch(request).catch(() => caches.match("/offline.html")));
  } else if (SHELL.includes(new URL(request.url).pathname)) {
    e.respondWith(fetch(request).catch(() => caches.match(request)));
  }
});
