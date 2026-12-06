// Loads each app's numbers after the page has appeared, so a slow app does not hold up the dashboard.
"use strict";
document.documentElement.classList.add("js");
document.addEventListener("DOMContentLoaded", () => {
  for (const box of document.querySelectorAll("[data-summary]")) {
    fetch(box.dataset.summary, { credentials: "same-origin", headers: { Accept: "text/html" } })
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
