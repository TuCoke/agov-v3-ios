(() => {
  "use strict";

  const token = new URLSearchParams(location.hash.slice(1)).get("autogo");
  if (!token) return;
  const endpoint = new URL("/__autogo/ws", location.href);
  endpoint.protocol = location.protocol === "https:" ? "wss:" : "ws:";
  endpoint.searchParams.set("token", token);
  const socket = new WebSocket(endpoint);
  const marker = "[data-ag-id]";
  const radioState = new WeakMap();
  let bindings = {};
  let sequence = 0;
  let applied = 0;
  let incremental = false;
  let ready = false;
  let applying = false;

  function widgets() {
    const controls = new Map();
    for (const element of document.querySelectorAll(marker)) {
      const id = element.dataset.agId;
      if (id && !controls.has(id)) controls.set(id, element);
    }
    return controls;
  }

  function findWidget(id) {
    return document.querySelector(`[data-ag-id="${CSS.escape(id)}"]`);
  }

  function collect(values, el) {
    const id = el.dataset.agId;
    const input = el instanceof HTMLInputElement;
    if (input && ["password", "file", "hidden"].includes(el.type)) return;
    const checkable = input && ["checkbox", "radio"].includes(el.type);
    const editable = input || el instanceof HTMLSelectElement || el instanceof HTMLTextAreaElement;
    if (editable) values[id] = checkable ? el.checked : el.value;
    if (!incremental) return;
    if (input && el.type === "radio") radioState.set(el, el.checked);

    const property = (name, value) => { values[`@autogo:${id}:${name}`] = JSON.stringify(value); };
    property("Visible", !el.hidden);
    property("Disabled", el.matches(":disabled"));
    property("Class", el.getAttribute("class") ?? "");
    property("Style", Object.fromEntries(Array.from(el.style, name => [name, el.style.getPropertyValue(name)])));
    property("Text", editable ? el.value : el.textContent ?? "");
    if (editable) property("Value", el.value);
    if (checkable) property("Checked", el.checked);
    if ("type" in el) property("Type", el.type);
    if ("readOnly" in el) property("ReadOnly", el.readOnly);
    if ("placeholder" in el) property("Placeholder", el.placeholder);
    if ("maxLength" in el) property("MaxLength", el.maxLength);
    if ("required" in el) property("Required", el.required);
    if (input && (el.type === "range" || el.type === "number")) {
      property("Min", el.min);
      property("Max", el.max);
      property("Step", el.step);
    }
  }

  function send(component = "", event = "", control = null) {
    if (!ready || socket.readyState !== WebSocket.OPEN) return;
    const partial = incremental && control !== null;
    const values = Object.create(null);
    for (const el of partial ? [control] : widgets().values()) collect(values, el);
    socket.send(JSON.stringify({ component, event, seq: ++sequence, applied, partial, values }));
  }

  function syncRadioPeers(control) {
    if (!incremental || control?.type !== "radio" || !control.checked || !control.name) return;
    // Browsers do not emit an event on the radio that was unchecked.
    for (const peer of control.getRootNode().querySelectorAll('input[type="radio"][data-ag-id]')) {
      if (peer !== control && peer.name === control.name && peer.form === control.form && radioState.get(peer) !== peer.checked) {
        send("", "", peer);
      }
    }
  }

  function onEvent(event) {
    const control = event.composedPath().find(el => el instanceof HTMLElement && el.matches(marker));
    if (!control || !ready || applying) return;
    const id = control.dataset.agId;
    if (event.type === "input" && event.isComposing) return;
    if (event.type === "click" || event.type === "input") syncRadioPeers(control);
    if (Object.hasOwn(bindings, id) && bindings[id].includes(event.type)) {
      if (event.type === "submit") event.preventDefault();
      send(id, event.type, control);
    } else if (["input", "change", "compositionend"].includes(event.type)) {
      send("", "", control);
    }
  }

  function apply(el, props) {
    if (!el) return;
    if (typeof props.text === "string") el.textContent = props.text;
    if (typeof props.enabled === "boolean" && "disabled" in el) el.disabled = !props.enabled;
    if (typeof props.visible === "boolean") el.hidden = !props.visible;
    if (typeof props.value === "string" && "value" in el && el.type !== "file") el.value = props.value;
    if (typeof props.checked === "boolean" && "checked" in el) el.checked = props.checked;
  }

  for (const event of ["click", "input", "change", "focusin", "focusout", "submit", "compositionend"]) {
    document.addEventListener(event, onEvent, true);
  }

  socket.addEventListener("message", ({ data }) => {
    const message = JSON.parse(data);
    switch (message.op) {
      case "init":
        bindings = message.bindings ?? {};
        incremental = message.partial === true;
        ready = true;
        send();
        break;
      case "set": {
        const el = findWidget(message.id);
        apply(el, message.props);
        applied = message.rev;
        if (incremental) {
          syncRadioPeers(el);
          if (el) send("", "", el);
        } else if ("value" in message.props || "checked" in message.props) send();
        break;
      }
      case "focus":
        applying = true;
        try {
          findWidget(message.id)?.focus();
        } finally {
          applying = false;
        }
        break;
      case "close":
        ready = false;
        document.querySelectorAll(marker).forEach(el => { if ("disabled" in el) el.disabled = true; });
        window.dispatchEvent(new Event("autogo-ui-close"));
        break;
    }
  });
  socket.addEventListener("close", () => { ready = false; });
})();
