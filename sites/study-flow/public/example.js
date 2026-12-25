const duration = document.getElementById("duration");
const available = document.getElementById("available");
const essay = document.getElementById("essay");
const result = document.getElementById("result");

function updatePlan() {
  const minutes = duration.valueAsNumber;
  const balance = minutes - 105;
  available.value = minutes + " мин";
  essay.textContent = Math.min(60, minutes - 45) + " мин";
  result.textContent = balance < 0
    ? "До конца эссе не хватает " + (-balance) + " мин."
    : "Обе задачи помещаются в план." + (balance ? " Свободно ещё " + balance + " мин." : "");
}

duration.addEventListener("input", updatePlan);
updatePlan();
