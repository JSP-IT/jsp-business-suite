// Loads each app's numbers and the Today feed after the page has appeared, so a slow app does not hold up the
// dashboard. Without JavaScript the numbers are links and the feed has a page of its own. On the calendar page it
// selects and copies the subscription address.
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
  for (const field of document.querySelectorAll("[data-select]")) {
    field.addEventListener("focus", () => field.select());
  }
  for (const button of document.querySelectorAll("[data-copy]")) {
    button.addEventListener("click", () => {
      const field = document.getElementById(button.dataset.copy);
      field.select();
      navigator.clipboard?.writeText(field.value).then(() => {
        button.textContent = button.dataset.copied;
      }, () => {});
    });
  }
});
