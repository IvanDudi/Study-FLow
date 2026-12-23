(() => {
  if (typeof BroadcastChannel !== "function") return;
  const form = document.getElementById("classroom-connect");
  let channel;
  let popup;
  form.addEventListener("submit", event => {
    if (popup && !popup.closed) {
      event.preventDefault();
      popup.focus();
      return;
    }
    popup = window.open("", "_blank", "popup,width=520,height=680");
    if (!popup) return;
    event.preventDefault();
    popup.opener = null;
    if (!channel) {
      channel = new BroadcastChannel("study-flow-classroom");
      channel.addEventListener("message", event => {
        if (event.data === "connected") location.reload();
      });
    }
    const request = popup.document.createElement("form");
    request.method = "post";
    request.action = form.action + "?popup=1";
    popup.document.body.append(request);
    request.submit();
  });
})();
