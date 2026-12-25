(() => {
  const viewport = document.querySelector(".deadline-viewport");
  const cell = document.getElementById(location.hash.slice(1));
  const slot = cell?.matches(".deadline-table td") ? cell : null;
  const allHours = document.querySelector(".show-hours input");
  if (slot && !slot.parentElement.querySelector(".deadline-card")) allHours.checked = true;
  if (slot) slot.scrollIntoView({block: "nearest"});
  for (const link of viewport.querySelectorAll(".deadline-week thead a")) {
    link.title = link.textContent;
    link.setAttribute("aria-label", link.textContent);
    link.dataset.short = ["Пн","Вт","Ср","Чт","Пт","Сб","Вс"][link.parentElement.cellIndex - 1];
  }
  viewport.addEventListener("click", event => {
    if (event.target.matches("td.calendar-cell")) {
      event.target.querySelector(".calendar-add").click();
    }
  });
  const updates = [];
  for (const card of viewport.querySelectorAll(".deadline-card")) {
    const preview = card.querySelector(".task-preview");
    if (!preview?.showModal) continue;
    const link = card.querySelector(".deadline-edit");
    link.setAttribute("aria-haspopup", "dialog");
    link.addEventListener("click", event => {
      if (preview.contains(event.target) || event.ctrlKey || event.metaKey) return;
      event.preventDefault();
      updateDeadline();
      preview.showModal();
    });
    const state = preview.querySelector("[data-due]");
    const initial = state.textContent;
    const warning = state.classList.contains("warning");
    function updateDeadline() {
      const ms = Number(state.dataset.due) * 1000 - Date.now();
      const minutes = Math.floor(ms / 60000);
      card.classList.toggle("is-soon", ms > 0 && minutes < 15);
      card.classList.toggle("is-overdue", ms <= 0);
      let text = initial;
      if (ms <= 0) text = "Просрочено";
      else if (minutes === 0) text = "До дедлайна меньше минуты";
      else if (minutes < 15) text = "До дедлайна осталось " + minutes + " мин";
      state.classList.toggle("warning", warning || minutes < 15);
      if (state.textContent !== text) state.textContent = text;
    }
    updateDeadline();
    updates.push(updateDeadline);
    preview.querySelector(".close-preview").addEventListener("click", () => preview.close());
    preview.addEventListener("click", event => {
      if (event.target !== preview) return;
      const rect = preview.getBoundingClientRect();
      if (event.clientX < rect.left || event.clientX > rect.right ||
          event.clientY < rect.top || event.clientY > rect.bottom) preview.close();
    });
  }
  if (updates.length) {
    const timer = setInterval(() => updates.forEach(update => update()), 1000);
    window.studyView?.signal.addEventListener("abort", () => clearInterval(timer));
  }
  const editor = document.querySelector("#calendar-editor");
  if (editor && typeof editor.showModal === "function") {
    editor.removeAttribute("open");
    editor.showModal();
    editor.addEventListener("cancel", event => {
      event.preventDefault();
      location.assign(editor.querySelector("#calendar-editor-cancel").href);
    });
  }
})();
