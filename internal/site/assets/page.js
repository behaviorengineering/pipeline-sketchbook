"use strict";
const topButton = document.getElementById("top");
addEventListener("scroll", () => { topButton.hidden = scrollY < 400; }, { passive: true });
topButton.addEventListener("click", () => scrollTo({ top: 0 }));

// checkRules tests what is drawn, not the data it was drawn from. Open any page with #check to see the result.
window.checkRules = () => {
  const failed = [];
  const need = (ok, rule) => { if (!ok) failed.push(rule); };
  const all = (q) => [...document.querySelectorAll(q)];
  const band = document.getElementById("band");
  need(band && band.getBoundingClientRect().height >= 4 && document.documentElement.dataset.owner, "the owner's band runs across the top");
  need(getComputedStyle(document.body).backgroundColor === "rgb(255, 255, 255)", "the page is white");
  for (const el of all("main *")) {
    const own = [...el.childNodes].some((n) => n.nodeType === 3 && n.data.trim());
    if (own && el.tagName !== "TITLE") need(parseFloat(getComputedStyle(el).fontSize) >= 14, `text is 14px or more: ${el.textContent.trim().slice(0, 40)}`);
  }
  for (const c of all(".card")) need(c.scrollHeight <= c.clientHeight + 1 && c.scrollWidth <= c.clientWidth + 1, `a map card holds all its text: ${c.querySelector("strong").textContent}`);
  need(!document.querySelector("table") || document.querySelector(".answer").getBoundingClientRect().bottom <= document.querySelector("table").getBoundingClientRect().top, "a board says its answer before its table");
  need(!document.querySelector(".map") || document.querySelector(".lead"), "a lead sits above the map");
  const way = all(".way li"), home = document.querySelector("a.mission,.problem");
  need(home || (way.length > 1 && way.every((l, i) => (i === way.length - 1 ? l.ariaCurrent === "page" : l.querySelector("a")))), "a breadcrumb leads from the front page to this one");
  const top = document.querySelector(".topline");
  need(!top || all(".topline a, .way li").every((l) => l.getBoundingClientRect().bottom <= top.getBoundingClientRect().bottom + 1), "the breadcrumb's row holds all its links");
  const body = document.querySelector(".body"), near = document.querySelector(".near");
  need(!body || (near && near.querySelector(".up") && near.querySelectorAll("[aria-current]").length === 1), "a board lists its siblings, itself and the way up");
  need(!body || !near || innerWidth <= 1000 || near.getBoundingClientRect().left >= body.getBoundingClientRect().right, "the list of siblings sits on the right");
  need(document.documentElement.scrollWidth <= innerWidth + 1, "the page itself does not scroll sideways");
  need(!document.body.textContent.includes("\u2014"), "no em dash");
  return failed;
};
if (location.hash === "#check") {
  const failed = window.checkRules();
  const out = document.createElement("pre");
  out.id = "check";
  out.textContent = failed.length ? `FAIL\n${[...new Set(failed)].join("\n")}` : "PASS";
  document.querySelector("main").prepend(out);
}
