"use strict";

// Only a public Web application ID belongs here. The Desktop JSON is never served.
const webClientID = "548013349718-q9g8h4mm16difhemadnru8v51h3sbcff.apps.googleusercontent.com";
const googleKey = "study-flow:web-client";
const clientPattern = /^[0-9]+-[a-zA-Z0-9_-]+\.apps\.googleusercontent\.com$/;
function webClient() {
  if (webClientID) return webClientID;
  try {
    const local = localStorage.getItem(googleKey);
    return clientPattern.test(local) ? local : "";
  } catch {
    return "";
  }
}

const courseScope = "https://www.googleapis.com/auth/classroom.courses.readonly";
// Google Auth Platform currently canonicalizes coursework.me.readonly to this
// equivalent student-submissions scope for student-owned work.
const courseworkScopes = [
  "https://www.googleapis.com/auth/classroom.student-submissions.me.readonly",
  "https://www.googleapis.com/auth/classroom.coursework.me.readonly"
];
const requestedScopes = [courseScope, courseworkScopes[0]];

function wireGoogle() {
  const setup = document.getElementById("client-setup");
  if (setup) {
    document.getElementById("site-origin").textContent = location.origin;
    const field = setup.elements.client;
    field.oninput = () => field.setCustomValidity("");
    setup.onsubmit = event => {
      event.preventDefault();
      const id = field.value.trim();
      if (!clientPattern.test(id)) {
        field.setCustomValidity("Вставь Client ID веб-приложения из Google Cloud.");
        field.reportValidity();
        return;
      }
      try {
        localStorage.setItem(googleKey, id);
        location.reload();
      } catch {
        showError("Браузер заблокировал сохранение Client ID.");
      }
    };
  }
  const form = document.getElementById("classroom-connect");
  if (!form) return;
  const button = form.querySelector("button");
  const hint = document.createElement("p");
  hint.className = "hint";
  hint.setAttribute("role", "status");
  form.after(hint);
  function failed(message) {
    button.disabled = false;
    hint.textContent = message;
  }
  function load() {
    button.disabled = true;
    hint.textContent = "Подключаем Google…";
    const script = document.createElement("script");
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.onload = () => failed("");
    script.onerror = () => {
      script.remove();
      failed("Не удалось загрузить окно Google. Проверь доступ к accounts.google.com и повтори вход.");
    };
    document.head.append(script);
  }
  form.onsubmit = event => {
    event.preventDefault();
    const oauth = window.google?.accounts?.oauth2;
    if (!oauth) {
      load();
      return;
    }
    button.disabled = true;
    hint.textContent = "Выбери аккаунт в окне Google.";
    const client = oauth.initTokenClient({
      client_id: webClient(),
      scope: requestedScopes.join(" "),
      include_granted_scopes: false,
      prompt: "select_account",
      callback: async response => {
        if (!response.access_token) {
          failed("Google не выдал токен доступа. Попробуй подключить аккаунт ещё раз.");
          return;
        }
        const reportedScopes = typeof response.scope === "string"
          ? new Set(response.scope.split(/\s+/).filter(Boolean))
          : null;
        const coursesGranted = reportedScopes
          ? reportedScopes.has(courseScope)
          : oauth.hasGrantedAllScopes(response, courseScope);
        const courseworkGranted = reportedScopes
          ? courseworkScopes.some(scope => reportedScopes.has(scope))
          : oauth.hasGrantedAllScopes(response, ...requestedScopes);
        if (!coursesGranted || !courseworkGranted) {
          const missing = [];
          if (!coursesGranted) missing.push("чтение курсов");
          if (!courseworkGranted) missing.push("чтение своих заданий");
          failed(`Google не подтвердил разрешение на ${missing.join(" и ")}. Проверь эти пункты в окне Google и нажми «Разрешить».`);
          return;
        }
        try {
          await callWorker({type: "token", token: response.access_token, seconds: Number(response.expires_in)});
          await navigate("/classroom", "GET", "", true);
        } catch (error) {
          failed(error.message);
        }
      },
      error_callback: () => failed("Вход прерван. Разреши всплывающие окна и попробуй снова.")
    });
    client.requestAccessToken();
  };
  if (!window.google?.accounts?.oauth2) load();
}
