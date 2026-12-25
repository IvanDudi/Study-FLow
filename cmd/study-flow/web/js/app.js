(() => {
  const button = document.querySelector(".theme-toggle");
  if (!button) return;
  let dark = false;
  try { dark = localStorage.getItem("study-flow-theme") === "dark"; } catch {}
  const apply = () => {
    document.body.dataset.theme = dark ? "dark" : "light";
    button.title = dark ? "Включить светлую тему" : "Включить тёмную тему";
    button.setAttribute("aria-label", button.title);
  };
  apply();
  button.addEventListener("click", () => {
    dark = !dark;
    apply();
    try { localStorage.setItem("study-flow-theme", dark ? "dark" : "light"); } catch {}
  });
})();

(() => {
  const pageError = document.querySelector("main > [role=alert]");
  const expandTarget = () => {
    const target = document.getElementById(location.hash.slice(1));
    const panel = target?.closest(".panel");
    if (!panel) return;
    if (panel.matches("details")) panel.open = true;
    if (panel.classList.contains("folded")) panel.querySelector(".fold-button").click();
  };

  for (const panel of document.querySelectorAll("main .panel")) {
    if (panel.matches("[role=alert]")) continue;
    const native = panel.matches("details");
    let heading = panel.querySelector(":scope > h2, :scope > .deadline-heading > h2, :scope > summary");
    if (!heading) {
      heading = document.createElement("h2");
      heading.textContent = panel.getAttribute("aria-label") || "Набор задач";
      panel.prepend(heading);
    }
    const key = "study-flow-fold:" + (panel.id || (panel.matches(".report-period") ? "period" : heading.textContent.trim()));
    const reveal = pageError || panel.querySelector('[role=alert], dialog, details[open], .notice') ||
      (panel.matches(".quick") && location.hash === "#add-task");
    let folded = false;
    try { folded = !reveal && localStorage.getItem(key) === "closed"; } catch {}
    const remember = closed => {
      try { localStorage.setItem(key, closed ? "closed" : "open"); } catch {}
    };
    if (native) {
      panel.open = !folded;
      panel.addEventListener("toggle", () => remember(!panel.open));
      continue;
    }
    const button = document.createElement("button");
    button.type = "button";
    button.className = "fold-button";
    button.textContent = heading.textContent;
    heading.replaceChildren(button);
    const apply = closed => {
      panel.classList.toggle("folded", closed);
      button.setAttribute("aria-expanded", String(!closed));
    };
    apply(folded);
    button.addEventListener("click", () => {
      const closed = !panel.classList.contains("folded");
      apply(closed);
      remember(closed);
    });
  }
  expandTarget();
  window.addEventListener("hashchange", expandTarget, {signal: window.studyView?.signal});
})();
