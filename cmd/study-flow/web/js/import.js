(() => {
  const form = document.querySelector("#list-form");
  if (form) {
    const titles = form.elements.titles;
    const file = form.querySelector('input[type="file"]');
    const output = form.querySelector("output");
    const count = () => {
      const lines = titles.value.split("\n").map(line => line.trim()).filter(Boolean);
      const n = new Set(lines).size;
      output.textContent = `Задачи · ${n} / 50` + (lines.length > n ? ` · Повторы: ${lines.length - n}` : "");
      titles.setCustomValidity(!n ? "Вставь названия задач" : n > 50 ? "Максимум 50 задач" : "");
    };
    titles.addEventListener("input", count);
    count();
    file.parentElement.hidden = false;
    file.addEventListener("change", async () => {
      const selected = file.files[0];
      if (!selected) return;
      file.value = "";
      if (selected.size > 64000) {
        output.textContent = "Файл больше 64 КБ";
        return;
      }
      try {
        const text = await selected.text();
        titles.value = [titles.value, text].filter(Boolean).join("\n");
        count();
        titles.focus();
      } catch {
        output.textContent = "Не удалось открыть файл";
      }
    });
  }
  const filters = document.querySelector("form.import-controls[method=get]");
  filters?.addEventListener("change", () => filters.requestSubmit());
  const search = document.querySelector("#work-search");
  if (!search) return;
  search.hidden = false;
  const rows = document.querySelectorAll(".assignments li");
  search.addEventListener("input", () => {
    const q = search.value.toLowerCase().trim();
    let matches = 0;
    for (const row of rows) {
      row.hidden = !row.querySelector("strong").textContent.toLowerCase().includes(q);
      if (!row.hidden) matches++;
    }
    document.querySelector("#no-matches").hidden = matches > 0;
  });
})();
