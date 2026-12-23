(() => {
  // Use the plan's civil date, even if the browser has a different time zone.
  const pad = n => String(n).padStart(2, "0");
  const parts = value => /^(\d{2})\/(\d{2})\/(\d{4})(?: (\d{2}:\d{2}))?$/.exec(value);
  const iso = m => m[3] + "-" + m[2] + "-" + m[1];
  const local = value => value.split("-").reverse().join("/");
  const clock = parts(document.querySelector("main").dataset.planNow);
  const choice = (text, click) => {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = text;
    button.addEventListener("click", click);
    return button;
  };

  function dayStrip(container, date, time, sync) {
    const strip = document.createElement("div");
    strip.className = "day-strip";
    const day = new Date(iso(clock) + "T00:00Z");
    const names = ["Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"];
    for (let i = 0; i < 7 && day.getUTCFullYear() <= 9999; i++) {
      const key = day.toISOString().slice(0, 10);
      const button = choice(names[day.getUTCDay()], () => {
        date.value = key;
        if (!time.value) time.value = "18:00";
        if (i === 0 && time.value <= clock[4]) time.value = "23:59";
        sync();
      });
      const n = document.createElement("b");
      n.textContent = pad(day.getUTCDate());
      button.append(n);
      button.dataset.day = key;
      button.title = (i === 0 ? "Сегодня · " : i === 1 ? "Завтра · " : "") + local(key);
      button.setAttribute("aria-label", button.title);
      strip.append(button);
      day.setUTCDate(day.getUTCDate() + 1);
    }
    container.append(strip);
    return () => {
      for (const button of strip.children) button.setAttribute("aria-pressed", String(button.dataset.day === date.value));
    };
  }

  function enhance(input) {
    const match = parts(input.value);
    if (input.value && !match) return;
    const date = document.createElement("input");
    date.type = "date";
    date.min = "0001-01-01";
    date.max = "9999-12-31";
    date.required = input.required;
    date.value = match ? iso(match) : "";
    if (date.type !== "date" || (match && !date.value)) return;
    if (input.dataset.calendar === "date") {
      // The weekly and report endpoints accept both ISO and DD/MM/YYYY.
      date.name = input.name;
      if (input.id) date.id = input.id;
      if (!date.value && input.name === "from_date" && clock) date.value = iso(clock);
      input.replaceWith(date);
      return;
    }
    const label = input.closest("label");
    const time = document.createElement("input");
    time.type = "time";
    time.required = input.required;
    time.value = match?.[4] || "";
    if (!label || time.type !== "time" || (match && !time.value)) return;

    const field = label.parentElement;
    const pair = document.createElement("div");
    pair.className = "date-pair";
    const name = label.textContent.trim();
    const hour = document.createElement("label");
    hour.textContent = "Время";
    time.setAttribute("aria-label", name + " · время");
    hour.append(time);
    input.type = "hidden";
    label.replaceWith(pair);
    label.replaceChildren(name, date);
    pair.append(label, hour, input);
    let highlight;
    const sync = () => {
      input.value = date.value && time.value ? local(date.value) + " " + time.value : "";
      highlight?.();
    };
    if (clock && input.name === "deadline" && input.closest("#add-task, #list-form")) {
      highlight = dayStrip(field, date, time, sync);
    }
    date.addEventListener("input", sync);
    time.addEventListener("input", sync);
    input.form.addEventListener("submit", sync);
    sync();
    return {date, time, sync};
  }

  for (const form of document.forms) {
    const start = form.querySelector("[name=start]");
    const end = form.querySelector("[name=end]");
    const suggest = clock && start && end && !start.value && !end.value &&
      !form.querySelector("[name=id], [name=slot]");
    const fields = {};
    for (const input of form.querySelectorAll("[data-calendar]")) {
      fields[input.name] = enhance(input);
    }
    if (suggest && fields.start && fields.end) {
      const a = fields.start, b = fields.end;
      const next = new Date(iso(clock) + "T" + clock[4] + "Z");
      next.setUTCMinutes(60);
      let auto = true;
      const finish = () => {
        if (!auto || !a.date.value || !a.time.value) return;
        const stop = new Date(a.date.value + "T" + a.time.value + "Z");
        stop.setUTCHours(stop.getUTCHours() + 1);
        if (stop.getUTCFullYear() > 9999) return;
        b.date.value = stop.toISOString().slice(0, 10);
        b.time.value = stop.toISOString().slice(11, 16);
        b.sync();
      };
      if (next.getUTCFullYear() <= 9999) {
        a.date.value = next.toISOString().slice(0, 10);
        a.time.value = next.toISOString().slice(11, 16);
        a.sync();
        finish();
      }
      for (const input of [a.date, a.time]) input.addEventListener("input", finish);
      for (const input of [b.date, b.time]) input.addEventListener("input", () => { auto = false; });
    }
  }

  for (const input of document.querySelectorAll('input[name="minutes"]')) {
    if (!input.closest("#add-task, #list-form, #calendar-editor")) continue;
    const options = document.createElement("div");
    options.className = "durations";
    const highlight = () => {
      for (const button of options.children) button.setAttribute("aria-pressed", String(button.textContent === input.value));
    };
    for (const minutes of ["15", "30", "45", "60"]) {
      const button = choice(minutes, () => { input.value = minutes; highlight(); });
      button.setAttribute("aria-label", minutes + " мин");
      options.append(button);
    }
    input.addEventListener("input", highlight);
    input.closest("label").after(options);
    highlight();
  }
  document.querySelector(".jump[href='#add-task']")?.addEventListener("click", () => {
    document.getElementById("add-task").open = true;
    document.querySelector("#add-task [name=title]").focus();
  });
})();

(() => {
  const form = document.querySelector("#add-task > form");
  if (!form) return;
  const title = form.querySelector('[name="title"]');
  const group = title.closest("label");
  const save = form.querySelector(".primary");
  const hint = document.createElement("small");
  hint.textContent = "Общий срок и категория · минуты на каждую задачу";
  hint.hidden = true;
  group.parentElement.after(hint);
  const control = (symbol, label) => {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = symbol;
    button.title = label;
    button.setAttribute("aria-label", label);
    return button;
  };
  const rows = document.createElement("div");
  rows.className = "task-rows";
  group.after(rows);
  const plus = control("+", "Ещё одна задача");
  const refresh = () => {
    const count = rows.children.length;
    hint.hidden = count === 1;
    save.textContent = count === 1 ? "Добавить" : "Добавить · " + count;
    plus.disabled = count >= 50;
    form.elements.minutes.min = count === 1 ? "0" : "1";
  };
  const add = input => {
    const row = document.createElement("div");
    const button = input === title ? plus : control("−", "Убрать задачу из набора");
    row.append(input, button);
    rows.append(row);
    if (button !== plus) button.onclick = () => {
      row.remove();
      refresh();
      plus.focus();
    };
    refresh();
  };
  title.setAttribute("aria-label", "Название задачи");
  group.remove();
  add(title);
  plus.onclick = () => {
    const input = title.cloneNode();
    input.value = "";
    input.placeholder = "Ещё одна задача";
    add(input);
    input.focus();
  };
})();
