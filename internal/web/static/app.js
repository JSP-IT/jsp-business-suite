// Loads each app's numbers and the Today feed after the page has appeared, so a slow app does not hold up the
// dashboard. Without JavaScript the numbers are links and the feed has a page of its own. On the calendar page it
// selects and copies the subscription address. The bell's number of unread notifications is loaded after the page
// too, and again every two minutes; a dismissed message goes away without reloading the page.
"use strict";
document.documentElement.classList.add("js");

function bell() {
  const count = document.querySelector("[data-bell-count]");
  if (!count) {
    return;
  }
  const status = document.querySelector("[data-bell-status]");
  let last = null;
  const load = () => {
    if (document.hidden) {
      return;
    }
    fetch(count.dataset.bellCount, { credentials: "same-origin", headers: { Accept: "application/json" } })
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(String(r.status)))))
      .then((answer) => {
        const n = Number(answer.unread) || 0;
        count.querySelector("[data-n]").textContent = String(n);
        count.hidden = n === 0;
        // A screen reader hears the number when it grows while the page is open, not on every page.
        if (status && last !== null && n > last) {
          status.textContent = answer.text;
        }
        last = n;
      })
      .catch(() => {});
  };
  load();
  setInterval(load, 120000);
}

function dismissals() {
  for (const form of document.querySelectorAll("form[data-dismiss]")) {
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      fetch(form.action, {
        method: "POST", credentials: "same-origin", headers: { Accept: "application/json" },
        body: new URLSearchParams(new FormData(form)),
      })
        .then((r) => {
          if (!r.ok) {
            throw new Error(String(r.status));
          }
          const box = form.closest(".banner");
          const all = box.parentElement;
          box.remove();
          if (!all.querySelector(".banner")) {
            all.remove();
          }
          document.getElementById("main")?.focus();
        })
        .catch(() => form.submit());
    });
  }
}

document.addEventListener("DOMContentLoaded", () => {
  bell();
  dismissals();
  const loadBox = (box, query = "") => {
    // Only the answer to the latest request is shown.
    const turn = (box.dataset.turn = String(Number(box.dataset.turn || 0) + 1));
    return fetch((box.dataset.summary || box.dataset.feed) + query, { credentials: "same-origin", headers: { Accept: "text/html" } })
      .then((r) => (r.ok ? r.text() : Promise.reject(new Error(String(r.status)))))
      .then((html) => {
        // The fragment is rendered and escaped by the portal itself.
        if (box.dataset.turn === turn) {
          box.innerHTML = html;
        }
        return true;
      })
      .catch(() => {
        box.querySelector(".js-only")?.remove();
        return false;
      });
  };
  for (const box of document.querySelectorAll("[data-summary], [data-feed]:not([data-loaded])")) {
    loadBox(box);
  }
  // "Only mine" is remembered by the portal and changes Today without reloading the page.
  document.querySelector("[data-only-mine]")?.addEventListener("change", (event) => {
    loadBox(document.querySelector("[data-feed]"), event.target.checked ? "?mine=1" : "?mine=0").then((ok) => {
      // The list must never disagree with the box: without an answer the choice opens as a page.
      if (!ok) {
        event.target.form.submit();
      }
    });
  });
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
