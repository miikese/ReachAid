const SHELL = "reachaid-shell-v2",
  PUBLIC = "reachaid-public-v1";
// The detail route is a static, anonymous shell. Its data is cached only by opt-in.
self.addEventListener("install", (event) =>
  event.waitUntil(
    caches
      .open(SHELL)
      .then((cache) =>
        cache.addAll([
          "/",
          "/service/",
          "/offline.html",
          "/favicon.svg",
          "/manifest.webmanifest",
        ]),
      ),
  ),
);
self.addEventListener("activate", (event) =>
  event.waitUntil(
    Promise.all([
      caches
        .keys()
        .then((keys) =>
          Promise.all(
            keys
              .filter(
                (key) =>
                  key.startsWith("reachaid-") && ![SHELL, PUBLIC].includes(key),
              )
              .map((key) => caches.delete(key)),
          ),
        ),
      self.clients.claim(),
    ]),
  ),
);
self.addEventListener("message", (event) => {
  if (event.data?.type !== "CACHE_PUBLIC") return;
  const path = event.data.url;
  if (!/^\/api\/v1\/services\/[a-f0-9-]{36}$/.test(path)) return;
  event.waitUntil(
    fetch(path, { credentials: "omit" }).then(async (response) => {
      if (!response.ok) return;
      const data = await response.clone().json();
      if (!data.id || !data.trust_status) return;
      const headers = new Headers(response.headers);
      headers.set("X-ReachAid-Synced", new Date().toISOString());
      const cache = await caches.open(PUBLIC);
      await cache.put(path, new Response(await response.text(), { headers }));
      const keys = await cache.keys();
      if (keys.length > 30) await cache.delete(keys[0]);
    }),
  );
});
self.addEventListener("fetch", (event) => {
  const request = event.request,
    url = new URL(request.url);
  if (
    request.method !== "GET" ||
    url.origin !== self.location.origin ||
    url.pathname.startsWith("/api/")
  )
    return;
  const asset =
    url.pathname.startsWith("/_next/static/") ||
    [
      "/favicon.svg",
      "/icon-192.png",
      "/icon-512.png",
      "/manifest.webmanifest",
    ].includes(url.pathname);
  const publicPage =
    request.mode === "navigate" &&
    ["/", "/service/", "/explore/", "/help-path/", "/categories/"].includes(
      url.pathname,
    );
  // Next.js data/prefetch requests must never replace a cached HTML document.
  if (!asset && !publicPage) return;
  event.respondWith(
    fetch(request)
      .then(async (response) => {
        if (
          response.ok &&
          (asset || response.headers.get("content-type")?.includes("text/html"))
        ) {
          const cache = await caches.open(SHELL);
          await cache.put(
            publicPage ? url.pathname : request,
            response.clone(),
          );
        }
        return response;
      })
      .catch(
        async () =>
          (await caches.match(publicPage ? url.pathname : request)) ||
          (publicPage ? await caches.match("/offline.html") : Response.error()),
      ),
  );
});
