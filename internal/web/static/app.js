// Loads each app's numbers and the Today feed after the page has appeared, so a slow app does not hold up the
// dashboard. Without JavaScript the numbers are links and the feed has a page of its own.
"use strict";
document.documentElement.classList.add("js");
document.addEventListener("DOMContentLoaded", () => {
  for (const box of document.querySelectorAll("[data-summary], [data-feed]")) {
    fetch(box.dataset.summary || box.dataset.feed, { credentials: "same-origin", headers: { Accept: "text/html" } })
      .then((r) => (r.ok ? r.text() : Promise.reject(new Error(String(r.status)))))
      .then((html) => {
        // The fragment is rendered and escaped by the portal itself.
        box.innerHTML = html;
      })
      .catch(() => {
        box.querySelector(".js-only")?.remove();
      });
  }
});
