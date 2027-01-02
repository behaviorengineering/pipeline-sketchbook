"use strict";
const topButton = document.getElementById("top");
addEventListener("scroll", () => { topButton.hidden = scrollY < 400; }, { passive: true });
topButton.addEventListener("click", () => scrollTo({ top: 0 }));

// Pointing at a map card, or tabbing to it, lights up every board and arrow on the route that led to it.
const map = document.querySelector(".map");
const story = document.getElementById("story");
// middle is how far the tree's start is from the middle of the window. The map opens with the two together.
const middle = () => map.getBoundingClientRect().left + parseFloat(map.style.getPropertyValue("--left")) - document.documentElement.clientWidth / 2;
const centre = () => { map.parentElement.scrollLeft += middle(); };
if (map) { centre(); addEventListener("resize", centre); }

// The mini map is a small copy of the whole map. Its frame is the part on the screen, and a click or a drag moves there.
const mini = document.getElementById("mini");
const shape = (name, set, into) => {
  const el = document.createElementNS("http://www.w3.org/2000/svg", name);
  for (const [key, value] of Object.entries(set)) el.setAttribute(key, value);
  return into.appendChild(el);
};
let frame;
const buildMini = () => {
  const wide = parseFloat(map.style.width), high = parseFloat(map.style.height), scale = Math.min(260 / wide, 240 / high);
  const small = shape("svg", { viewBox: `0 0 ${wide} ${high}`, width: wide * scale, height: high * scale }, mini);
  for (const arrow of map.querySelectorAll(".arrow")) shape("path", { class: "link", d: arrow.getAttribute("d") }, small);
  for (const card of map.querySelectorAll(".card")) shape("rect", { class: "box", "data-of": card.dataset.board, x: card.offsetLeft, y: card.offsetTop, width: card.offsetWidth, height: card.offsetHeight, rx: 20 }, small);
  frame = shape("rect", { class: "frame" }, small);
};
// onScreen is the part of the map in the window, measured from the map's own corner.
const onScreen = () => {
  const at = map.getBoundingClientRect(), wide = parseFloat(map.style.width), high = parseFloat(map.style.height);
  const left = Math.max(0, -at.left), top = Math.max(0, -at.top);
  const width = Math.min(wide, document.documentElement.clientWidth - at.left) - left, height = Math.min(high, innerHeight - at.top) - top;
  return { left, top, width, height, all: width >= wide && height >= high, none: width <= 0 || height <= 0 };
};
const drawFrame = () => {
  const seen = onScreen();
  mini.hidden = seen.all || seen.none;
  if (mini.hidden) return;
  for (const [key, value] of Object.entries({ x: seen.left, y: seen.top, width: seen.width, height: seen.height })) frame.setAttribute(key, value);
};
const goTo = (e) => {
  const small = mini.firstChild.getBoundingClientRect(), at = map.getBoundingClientRect(), scale = parseFloat(map.style.width) / small.width;
  map.parentElement.scrollLeft += at.left + (e.clientX - small.left) * scale - document.documentElement.clientWidth / 2;
  scrollBy({ top: at.top + (e.clientY - small.top) * scale - innerHeight / 2, behavior: "instant" });
  drawFrame();
};
if (map) {
  buildMini();
  drawFrame();
  for (const on of ["scroll", "resize"]) addEventListener(on, drawFrame, { passive: true });
  map.parentElement.addEventListener("scroll", drawFrame, { passive: true });
  mini.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    goTo(e);
    addEventListener("pointermove", goTo);
    for (const off of ["pointerup", "pointercancel"]) addEventListener(off, () => removeEventListener("pointermove", goTo), { once: true });
  });
}
// tell writes the route as a short story, one line for each board: its name, then what we found.
const tell = (route) => {
  story.hidden = !route.length;
  if (!route.length) return;
  story.querySelector("ol").replaceChildren(...route.map((card) => {
    const step = document.createElement("li"), asked = document.createElement("span"), found = document.createElement("b");
    asked.textContent = card.dataset.name;
    found.textContent = card.dataset.answer || "Not started yet.";
    step.append(asked, found);
    return step;
  }));
  const box = route.at(-1).getBoundingClientRect();
  // The story stays on its side until it would cover the card, so it does not jump about.
  const left = story.classList.contains("left");
  story.classList.toggle("left", box.left > 420 && (left || box.right > innerWidth - 420));
};
let leaving;
const trace = (card) => {
  clearTimeout(leaving);
  const route = [];
  map.classList.toggle("tracing", !!card);
  for (const el of [...map.querySelectorAll(".lit"), ...mini.querySelectorAll(".lit")]) el.classList.remove("lit");
  for (let at = card; at; at = map.querySelector(`[data-board="${at.dataset.above}"]`)) {
    at.classList.add("lit");
    mini.querySelector(`[data-of="${at.dataset.board}"]`).classList.add("lit");
    route.unshift(at);
    map.querySelector(`[data-from="${at.dataset.above}"][data-to="${at.dataset.board}"]`)?.classList.add("lit");
  }
  tell(route);
};
// leave waits before it clears the route, so moving from one card to the next does not flash the page.
const leave = () => {
  clearTimeout(leaving);
  leaving = setTimeout(() => trace(null), 400);
};
addEventListener("keydown", (e) => { if (e.key === "Escape" && map) trace(null); });
for (const card of map ? map.querySelectorAll(".card") : []) {
  for (const on of ["pointerenter", "focus"]) card.addEventListener(on, () => trace(card));
  for (const off of ["pointerleave", "blur"]) card.addEventListener(off, leave);
}

// checkMini points at each box on the mini map, and looks for its card in the window and inside the frame.
const checkMini = (need) => {
  const was = [map.parentElement.scrollLeft, scrollY], cards = [...map.querySelectorAll(".card")];
  const seen = onScreen();
  need(mini.hidden === (seen.all || seen.none), "a mini map shows when the map is bigger than the window");
  if (!mini.hidden) {
    need(mini.querySelectorAll(".box").length === cards.length, "the mini map has one box for each board");
    for (const card of cards) {
      const spot = mini.querySelector(`[data-of="${card.dataset.board}"]`).getBoundingClientRect();
      mini.dispatchEvent(new PointerEvent("pointerdown", { clientX: spot.left + spot.width / 2, clientY: spot.top + spot.height / 2 }));
      dispatchEvent(new PointerEvent("pointerup"));
      const at = card.getBoundingClientRect(), edge = frame.getBoundingClientRect(), x = at.left + at.width / 2, y = at.top + at.height / 2;
      need(x > 0 && x < innerWidth && y > 0 && y < innerHeight, `the mini map moves to the board you point at: ${card.dataset.name}`);
      need(edge.left <= spot.left + spot.width / 2 && edge.right >= spot.left + spot.width / 2 && edge.top <= spot.top + spot.height / 2 && edge.bottom >= spot.top + spot.height / 2, `the mini map's frame is the part on the screen: ${card.dataset.name}`);
    }
  }
  map.parentElement.scrollLeft = was[0];
  scrollTo({ top: was[1], behavior: "instant" });
  drawFrame();
};

// checkRules tests what is drawn, not the data it was drawn from. Open any page with #check to see the result.
window.checkRules = () => {
  const failed = [];
  const need = (ok, rule) => { if (!ok) failed.push(rule); };
  const all = (q) => [...document.querySelectorAll(q)];
  const band = document.getElementById("band");
  need(band && band.getBoundingClientRect().height >= 4 && document.documentElement.dataset.owner, "the owner's band runs across the top");
  document.body.style.transition = "none";
  need(getComputedStyle(document.body).backgroundColor === "rgb(255, 255, 255)", "the page is white");
  for (const el of all("main *")) {
    const own = [...el.childNodes].some((n) => n.nodeType === 3 && n.data.trim());
    if (own && el.tagName !== "TITLE") need(parseFloat(getComputedStyle(el).fontSize) >= 14, `text is 14px or more: ${el.textContent.trim().slice(0, 40)}`);
  }
  for (const c of all(".card")) need(c.scrollHeight <= c.clientHeight + 1 && c.scrollWidth <= c.clientWidth + 1, `a map card holds all its text: ${c.dataset.name}`);
  for (const c of all(".card:not(.planned)")) {
    const title = c.querySelector("strong"), why = c.querySelector(".why");
    need(title.textContent.length > c.dataset.name.length + 2 && !title.textContent.trim().endsWith("?"), `a tested card's title says the outcome: ${c.dataset.name}`);
    need(!why || (parseFloat(getComputedStyle(title).fontSize) <= parseFloat(getComputedStyle(why).fontSize) + 1 && getComputedStyle(why).color === getComputedStyle(title).color), `a card's title does not drown its description: ${c.dataset.name}`);
  }
  for (const l of all(".way li,.near a,.near [aria-current]")) need(l.textContent.length <= 70, `links are short: ${l.textContent}`);
  need(!document.querySelector("table") || document.querySelector(".answer").getBoundingClientRect().bottom <= document.querySelector("table").getBoundingClientRect().top, "a board says its answer before its table");
  // The order of importance on a board: the answer leads by a clear step, and each level under it is quieter.
  const size = (q) => { const el = document.querySelector(q); return el && parseFloat(getComputedStyle(el).fontSize); };
  const levels = [".verdict", ".answer .first", ".answer .rest"].map(size).filter(Boolean);
  need(levels.every((s, i) => !i || s < levels[i - 1]), "each part of the answer is smaller than the one above it");
  const rest = all("main *").filter((el) => !el.closest(".verdict") && [...el.childNodes].some((n) => n.nodeType === 3 && n.data.trim()));
  need(!size(".verdict") || rest.every((el) => parseFloat(getComputedStyle(el).fontSize) * 2 <= size(".verdict")), "the answer is at least twice the size of anything else");
  const because = document.querySelector(".because");
  need(!because || document.querySelector(".body h1").getBoundingClientRect().top - because.getBoundingClientRect().bottom >= 32, "a board says why it was run before its question, set apart from it");
  const crumbs = document.querySelector(".topline"), opening = document.querySelector(".body")?.firstElementChild;
  need(!crumbs || !opening || opening.getBoundingClientRect().top - crumbs.getBoundingClientRect().bottom >= 48, "the breadcrumb leaves room before the first thing a board says");
  const sizes = new Set(all("main *").filter((el) => [...el.childNodes].some((n) => n.nodeType === 3 && n.data.trim())).map((el) => getComputedStyle(el).fontSize));
  need(sizes.size <= 5, `a page uses at most five text sizes: ${[...sizes].join(", ")}`);
  for (const el of all("main tbody td *")) need(getComputedStyle(el).fontWeight < 600 || el.matches(".result strong"), `in a table only the results are bold: ${el.textContent.slice(0, 40)}`);
  for (const el of all("main tbody tr:not(.group) > *")) need(parseFloat(getComputedStyle(el).paddingTop) >= 20 && parseFloat(getComputedStyle(el).paddingBottom) >= 20, "a table's rows have room between them");
  need(!document.querySelector(".ran") || document.querySelector(".results").getBoundingClientRect().bottom <= document.querySelector(".ran").getBoundingClientRect().top, "a table gives the results before how each one ran");
  need(!size(".body") || !size(".answer .first") || size(".body h1") < Math.max(...levels), "the title is smaller than the answer");
  need(!size(".now strong") || size(".now strong") > size("h1"), "a mission's score is the largest thing on its page");
  for (const el of all(".answer .first,.answer .rest,.asked,.goal,.lead")) need(getComputedStyle(el).fontWeight < 600, `a whole sentence is not in heavy type: ${el.textContent.slice(0, 40)}`);
  for (const b of all("main p b:not(.v), main li b:not(.v)")) need(b.closest("#story") || (getComputedStyle(b).display === "inline" && getComputedStyle(b).fontSize === getComputedStyle(b.parentElement).fontSize && b.textContent !== b.parentElement.textContent), `bold marks an idea inside its sentence: ${b.textContent.slice(0, 40)}`);
  const said = document.querySelector(".body .answer"), shown = document.querySelector(".body .scroll");
  need(!said || !shown || shown.getBoundingClientRect().top - said.getBoundingClientRect().bottom >= 40, "white space sets the answer apart from the table");
  const heads = all("main thead th").slice(1), beats = heads.filter((h) => h.matches(".beat"));
  need(heads.every((h, i) => h.textContent.startsWith(`${heads.length - i}. `)), "a board numbers its versions, and the newest is on the left");
  need(heads.length < 2 || (beats.length === 1 && beats[0].textContent.includes("The one to beat")), "a board marks one version as the one to beat");
  for (const row of all("main tbody tr:not(.group)")) {
    need(heads.every((h, i) => getComputedStyle(row.cells[i + 1]).backgroundColor === getComputedStyle(h).backgroundColor), "the version to beat is shaded from top to bottom");
  }
  for (const bar of all("main .result .bar")) {
    const box = bar.getBoundingClientRect(), fill = bar.querySelector("i").getBoundingClientRect(), said = bar.parentElement.textContent.match(/ of [0-9]+ \(([0-9]+)%\)/);
    need(box.height >= 120 && Math.abs(box.bottom - fill.bottom) <= 3, `a result is a tall bar that stands on one line: ${bar.parentElement.textContent}`);
    need(said && Math.abs(fill.height / (box.height - 2) - said[1] / 100) < 0.03, `a bar is as tall as its share, and says the count and the share: ${bar.parentElement.textContent}`);
  }
  need(heads.length < 2 || all("main th[scope=row]").some((h) => h.textContent.startsWith("Price")) || document.querySelector("main").textContent.includes("No price is shown"), "a board gives its prices, or says why it has none");
  need(heads.length < 2 || beats.every((h) => getComputedStyle(h).backgroundColor !== "rgba(0, 0, 0, 0)"), "the version to beat stands out");
  for (const m of all(".move:not(.offscale)")) need(/ version [0-9]+$/.test(m.textContent) && !m.closest(".beat"), `a change names the version it is measured from: ${m.textContent}`);
  need(!document.querySelector(".map") || document.querySelector(".lead"), "a lead sits above the map");
  // A cap wider than this window would not show in the drawn width, so the style is checked too.
  for (let el = map || document.querySelector("main"); el && el !== document.body; el = el.parentElement) need(getComputedStyle(el).maxWidth === "none", "the page uses the full width of the window");
  need(Math.abs(document.querySelector("main").getBoundingClientRect().width - document.documentElement.clientWidth) <= 1, "the page uses the full width of the window");
  if (map) {
    const box = map.parentElement.getBoundingClientRect();
    need(Math.abs(box.left) <= 1 && Math.abs(box.right - document.documentElement.clientWidth) <= 1, "the map runs from one edge of the window to the other");
    need(Math.abs(middle()) <= 2, "the tree starts in the middle of the window");
    checkMini(need);
  }
  const cards = all(".card").map((el) => ({ el, above: el.dataset.above, box: el.getBoundingClientRect(), name: el.dataset.name }));
  cards.forEach((a, i) => {
    need(a.el.target === "_blank", `a map card opens in a new tab, so the map stays: ${a.name}`);
    const before = cards.find((c) => c.el.dataset.board === a.above);
    need(!before || before.box.bottom < a.box.top, `a board sits under the one that led to it: ${a.name}`);
    for (const b of cards.slice(i + 1)) {
      const apart = Math.max(a.box.left, b.box.left) - Math.min(a.box.right, b.box.right);
      const level = a.box.top < b.box.bottom && b.box.top < a.box.bottom;
      need(!level || apart >= (a.above === b.above ? 1 : 60), `cards do not overlap, and there is air between branches: ${a.name} and ${b.name}`);
    }
    const side = story.matches(".left");
    a.el.dispatchEvent(new Event("pointerenter"));
    need(side === story.matches(".left") || (side ? a.box.left <= 420 : a.box.right > innerWidth - 420), `the story keeps its side unless it would cover the card: ${a.name}`);
    need(getComputedStyle(document.body).backgroundColor !== "rgb(255, 255, 255)" && getComputedStyle(a.el).backgroundColor === "rgb(255, 255, 255)", `the page darkens behind the lit route: ${a.name}`);
    const boards = map.querySelectorAll(".card.lit").length, arrows = map.querySelectorAll(".arrow.lit").length;
    need(a.el.matches(".lit") && boards === arrows + 1 && (!a.above || boards > 1), `pointing at a card lights its whole route: ${a.name}`);
    const steps = story.querySelectorAll("li"), told = story.getBoundingClientRect();
    need(steps.length === boards && steps[boards - 1].firstChild.textContent === a.name, `the story has one line for each board on the route: ${a.name}`);
    need(story.scrollHeight <= story.clientHeight + 1 || innerHeight < 800, `the whole story fits on the screen: ${a.name}`);
    need(innerWidth < 1200 || told.right <= a.box.left || told.left >= a.box.right, `the story does not cover its own card: ${a.name}`);
    a.el.dispatchEvent(new Event("pointerleave"));
    need(map.matches(".tracing") && !story.hidden, `the route stays lit while the pointer moves to the next card: ${a.name}`);
  });
  dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
  need(!document.querySelector(".tracing,.lit,#story:not([hidden])"), "the map goes back to normal on Escape");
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
