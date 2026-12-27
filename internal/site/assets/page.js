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
  for (const s of all("figure svg")) {
    for (const t of s.querySelectorAll("text")) {
      const a = t.getBoundingClientRect(), b = s.getBoundingClientRect();
      need(a.left >= b.left - 1 && a.right <= b.right + 1 && a.top >= b.top - 1 && a.bottom <= b.bottom + 1, `chart text stays inside its chart: ${t.textContent}`);
    }
    const labels = [...s.querySelectorAll(".value,.axis,.passlabel")].map((t) => [t.textContent, t.getBoundingClientRect()]);
    labels.forEach(([n, a], i) => labels.slice(i + 1).forEach(([o, b]) => need(a.right <= b.left || b.right <= a.left || a.bottom <= b.top + 3 || b.bottom <= a.top + 3, `chart labels do not overlap: ${n} and ${o}`)));
  }
  for (const f of all("figure,table,.map")) need(document.querySelector(".lead"), "a lead sits above each chart and table");
  const heads = all("thead th").slice(1);
  for (const s of all("figure svg")) for (const c of s.querySelectorAll("circle")) {
    const x = c.getBoundingClientRect(), mid = x.left + x.width / 2;
    need(heads.some((h) => { const r = h.getBoundingClientRect(); return Math.abs(r.left + r.width / 2 - mid) < 3; }), "each mark sits over its experiment's column");
  }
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
