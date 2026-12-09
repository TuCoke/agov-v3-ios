(() => {
  const { options, controls, properties, propertyPrefix } = window.AutoGoDesign;
  const rules = Vue.reactive(window.AutoGoDesign.rules);
  const byId = new Map(controls.map((c) => [c.id, c]));
  const committedText = new WeakMap();
  const textTypes = new Set(["TextBox", "TextArea", "Password"]);
  const directChanges = new Set(["RadioGroup", "CheckGroup", "Switch", "Rating", "Group", "SubForm"]);
  const pickerTypes = new Set(["Select", "DatePicker", "TimePicker", "Cascader"]);
  const mountedAt = new Map();
  const rowAt = new Map();
  const tableRows = new WeakMap();
  const rowContext = new WeakMap();
  const form = formCreateMobile.$form();
  let ready = false;
  const token = new URLSearchParams(location.hash.slice(1)).get("autogo");
  const url = new URL("/__autogo/ws", location.href);
  url.protocol = location.protocol === "https:" ? "wss:" : "ws:";
  if (token) url.searchParams.set("token", token);
  const socket = token ? new WebSocket(url) : null;
  let api,
    bindings,
    incremental = false,
    sequence = 0,
    applied = 0,
    applying = 0;

  const target = (c) => c.field ?? c.id;
  function scope(c) {
    const owner = byId.get(c.owner);
    if (!owner || c.column !== undefined) return owner ? scope(owner) : api;
    const sources = childScopes(owner);
    const recent = mountedAt.get(c.id);
    return (
      sources[rowAt.get(c.owner)] ??
      sources.find((source) => source === recent || source.contains?.(recent)) ??
      sources[0]
    );
  }
  function childScopes(owner) {
    const parent = scope(owner);
    const forms = (parent && tableRows.get(Vue.toRaw(parent))?.get(owner.field)) ?? parent?.getSubForm(target(owner));
    return Array.isArray(forms) ? forms : forms ? [forms] : [];
  }
  function rememberScope(c, source) {
    if (!source || !c.owner) return;
    mountedAt.set(c.id, source);
    const row =
      rowContext.get(source) ??
      childScopes(byId.get(c.owner)).findIndex((form) => form === source || form.contains?.(source));
    if (row >= 0) rowAt.set(c.owner, row);
  }
  function getRule(c) {
    if (c.column === undefined) return scope(c)?.getRule(target(c));
    const table = getRule(byId.get(c.owner));
    const column = table?.props?.columns?.[c.column];
    return (
      column && {
        props: { ...column, width: column.style?.width, color: column.style?.color, disabled: column.disabled },
        style: column.style,
        class: column.class,
        hidden: column.hidden,
      }
    );
  }
  const readValue = (c) => scope(c)?.getValue(c.field);
  const textValue = (c) => String(readValue(c) ?? "");
  const propertyKey = (id, name) => propertyPrefix + id + ":" + name;
  const number = (value, fallback) =>
    value == null || value === "" || !Number.isFinite(Number(value)) ? fallback : Number(value);

  function sliderValue(value, props = {}) {
    const min = number(props.min, 0);
    const max = Math.max(min, number(props.max, 100));
    const step = number(props.step, 1);
    const clamp = (v, fallback) => {
      let n = number(v, fallback);
      if (step > 0 && n > min && n < max) n = Number((min + Math.round((n - min) / step) * step).toPrecision(12));
      return Math.min(max, Math.max(min, n));
    };
    if (props.range) {
      const pair = Array.isArray(value) ? value : [value, max];
      return [clamp(pair[0], min), clamp(pair[1], max)].sort((a, b) => a - b);
    }
    return clamp(Array.isArray(value) ? value[0] : value, min);
  }

  function readProperty(c, rule, spec) {
    let value;
    switch (spec.source) {
      case "prop":
        value = rule.props?.[spec.key];
        break;
      case "value": {
        value = readValue(c);
        if (c.type === "TableForm" && Array.isArray(value) && rule.props?.filterEmptyColumn !== false) {
          value = value.filter((row) => row && Object.values(row).some((cell) => cell != null && cell !== ""));
        }
        break;
      }
      case "style":
        value = rule.style?.[spec.key];
        break;
      case "html":
        return rule.props?.innerHTML ?? "";
      case "rule":
        value = rule[spec.key];
        break;
      case "visible":
        return !rule.hidden && rule.display !== false;
      case "text":
        return (rule.children ?? []).filter((child) => typeof child === "string").join("");
      case "textValue":
        return textValue(c);
      case "sliderValue": {
        const value = sliderValue(readValue(c), rule.props);
        return Array.isArray(value) ? value[0] : value;
      }
      case "sliderRange": {
        const value = sliderValue(readValue(c), rule.props);
        return Array.isArray(value) ? value : [value, value];
      }
    }
    if (spec.go === "bool") return typeof value === "boolean" ? value : spec.fallback;
    if (spec.go === "int" || spec.go === "float64") return number(value, spec.fallback);
    if (spec.go === "string") {
      if (typeof value === "string") return value;
      if (spec.source === "rule" && typeof value === "object" && typeof value?.title === "string") return value.title;
      if (spec.source === "rule" && typeof value === "object" && typeof value?.info === "string") return value.info;
      return spec.fallback;
    }
    if (spec.go === "any") return value ?? spec.fallback;
    if (spec.go.startsWith("[]")) return Array.isArray(value) ? value : spec.fallback;
    return value && typeof value === "object" && !Array.isArray(value) ? value : spec.fallback;
  }

  function send(id = "", event = "", changedId = id, data = []) {
    if (!ready || !api || !bindings || socket?.readyState !== WebSocket.OPEN) return;
    const changed = byId.get(changedId);
    const partial = incremental && !!changed;
    const values = Object.create(null);
    for (const c of partial ? [changed] : controls) {
      const rule = getRule(c);
      if (!rule) continue;
      if (c.owner) {
        const owner = byId.get(c.owner);
        const sources = childScopes(owner);
        const row = rowAt.get(c.owner);
        values[propertyKey(c.id, "EventRow")] = String(
          c.column !== undefined || owner.type === "SubForm"
            ? -1
            : row < sources.length
              ? row
              : sources.indexOf(scope(c)),
        );
      }
      if (c.id === id && event) values[propertyKey(c.id, "EventArgs")] = JSON.stringify(data, serializable);
      if (textTypes.has(c.type)) values[c.id] = textValue(c);
      for (const [name, spec] of Object.entries(properties[c.type])) {
        values[propertyKey(c.id, name)] = JSON.stringify(readProperty(c, rule, spec), serializable);
      }
    }
    if (!Object.hasOwn(bindings, id) || !bindings[id].includes(event)) {
      id = "";
      event = "";
    }
    socket.send(JSON.stringify({ component: id, event, seq: ++sequence, applied, partial, values }));
  }

  function serializable(key, value) {
    if (typeof Event !== "undefined" && value instanceof Event) return undefined;
    if (typeof Node !== "undefined" && value instanceof Node) return undefined;
    if (key === "formCreateInject" || key.startsWith("_fc_")) return undefined;
    if (typeof File !== "undefined" && value instanceof File) {
      return { name: value.name, size: value.size, type: value.type, lastModified: value.lastModified };
    }
    if (typeof value === "function" || (key === "content" && typeof value === "string" && value.startsWith("data:")))
      return undefined;
    return value;
  }

  function commitText(c, rule) {
    const value = textValue(c);
    if (!rule || committedText.get(rule) === value) return;
    committedText.set(rule, value);
    send(c.id, "change");
  }

  function dispatch(c, event, source, data = []) {
    if (!ready || applying || (event && c.events && !c.events.includes(event))) return;
    void Vue.nextTick(() => {
      if (applying) return;
      rememberScope(c, source);
      if (textTypes.has(c.type) && event === "blur") commitText(c, getRule(c));
      send(c.id, event, c.id, data);
    });
  }

  function connect(rule, c) {
    const events =
      c.events ??
      (c.type === "TextBox"
        ? ["blur", "focus", "change", "input", "clear"]
        : c.type === "Slider"
          ? ["change", "input"]
          : ["click"]);
    rule.inject = true;
    const hooks = {};
    for (const name of events) {
      if (
        directChanges.has(c.type) ||
        (textTypes.has(c.type) && ["input", "change"].includes(name)) ||
        (c.type === "Slider" && name === "input")
      )
        continue;
      const native =
        c.type === "Tabs"
          ? ({ tabClick: "clickTab", tabChange: "change" }[name] ?? name)
          : c.type === "Upload"
            ? ({ remove: "delete", preview: "clickPreview", exceed: "oversize" }[name] ?? name)
            : name;
      hooks[native] = (detail, ...args) => {
        if (detail?.self?.props?.disabled === true) return;
        dispatch(c, name, detail?.api, args);
      };
    }
    if (textTypes.has(c.type) || c.type === "Slider" || directChanges.has(c.type)) {
      const name = directChanges.has(c.type) ? "change" : "input";
      hooks["update:modelValue"] = (detail, value) => dispatch(c, name, detail?.api, [value]);
    }
    if (textTypes.has(c.type)) {
      committedText.set(rule, String(rule.value ?? ""));
      if (c.type !== "TextArea")
        hooks.keypress = (detail, e) => {
          if (applying || !ready || e?.isComposing || (e?.key !== "Enter" && e?.keyCode !== 13)) return;
          void Vue.nextTick(() => {
            if (applying) return;
            rememberScope(c, detail?.api);
            commitText(c, getRule(c));
          });
        };
    } else if (c.type === "Slider") rule.value = sliderValue(rule.value, rule.props);
    else if (pickerTypes.has(c.type)) {
      rule.type = "autogoPicker";
      rule.optionsTo = "props.options";
      rule.props = { ...rule.props, kind: c.type };
    } else if (c.type === "Upload") {
      rule.type = "autogoUpload";
      hooks.stateUpdate = (detail) => dispatch(c, "", detail?.api);
    } else if (c.type === "Tabs") {
      rule.type = "autogoTabs";
      hooks.activeUpdate = (details, value) => {
        const current = details?.api?.getRule(target(c));
        if (current) current.props.active = value;
      };
      const first = (rule.children ?? []).find(
        (child) => typeof child === "object" && child?.type?.toLowerCase() === "vantab",
      );
      rule.props = { active: first?.props?.name ?? 0, ...rule.props };
    } else if (c.type === "Collapse") {
      hooks["update:modelValue"] = (details, value) => {
        const current = details?.api?.getRule(target(c));
        if (current) current.props.modelValue = value;
      };
    } else if (c.type === "Tag") {
      hooks.close = (detail) => {
        if (detail?.self?.props?.disabled === true) return;
        detail?.api?.hidden(true, target(c));
        dispatch(c, "close", detail?.api);
      };
    } else if (c.type === "Html") {
      const html = (rule.children ?? []).filter((child) => typeof child === "string").join("");
      rule.type = "div";
      rule.props = { ...rule.props, innerHTML: safeMarkup(html) };
      delete rule.children;
    } else if (c.type === "Calendar" || c.type === "CalendarRange") {
      rule.type = "autogoCalendar";
      rule.props = { ...rule.props, type: c.type === "CalendarRange" ? "range" : (rule.props?.type ?? "single") };
      hooks["update:modelValue"] = (detail) => dispatch(c, "", detail?.api);
    } else if (c.type === "TableForm") {
      rule.type = "autogoTable";
    }
    rule.on = hooks;
  }

  function visit(items) {
    for (const rule of Array.isArray(items) ? items : []) {
      if (typeof rule !== "object" || !rule) continue;
      const c = byId.get(rule.id ?? rule.name);
      if (c) connect(rule, c);
      visit(rule.children);
      visit(rule.props?.rule);
      for (const column of rule.props?.columns ?? []) visit(column.rule);
    }
  }
  function safeMarkup(value) {
    const doc = new DOMParser().parseFromString(value, "text/html");
    const allowed = new Set("div span strong em b i u p br ul ol li h1 h2 h3 pre code".split(" "));
    for (const el of doc.body.querySelectorAll("*")) {
      if (!allowed.has(el.localName)) el.remove();
      else for (const name of el.getAttributeNames()) el.removeAttribute(name);
    }
    return doc.body.innerHTML;
  }

  function registerWidget(name, events, setup) {
    formCreateMobile.component(
      name,
      Vue.defineComponent({
        name,
        inheritAttrs: false,
        props: { modelValue: null },
        emits: ["update:modelValue", ...events],
        setup,
      }),
    );
  }

  const list = (value) => (Array.isArray(value) ? value : []);
  const same = (left, right) => JSON.stringify(left) === JSON.stringify(right);
  const asList = (value) => (value == null || value === "" ? [] : Array.isArray(value) ? value : [value]);
  const optionList = (value) =>
    list(value).map((entry) =>
      entry != null && typeof entry === "object"
        ? {
            ...entry,
            text: entry.text ?? entry.label ?? String(entry.value ?? ""),
            ...(entry.children ? { children: optionList(entry.children) } : {}),
          }
        : { text: String(entry), value: entry },
    );
  const localDate = (value) => {
    if (value instanceof Date) return value;
    const match = typeof value === "string" && /^(\d{4})[-/](\d{1,2})[-/](\d{1,2})(?:$|T)/.exec(value);
    if (match) return new Date(+match[1], +match[2] - 1, +match[3]);
  };
  const forwarded = (attrs) => ({ class: attrs.class, style: attrs.style, id: attrs.id, onClick: attrs.onClick });

  function setupPicker(props, { attrs, emit, expose }) {
    const show = Vue.ref(false);
    const draft = Vue.ref([]);
    const input = Vue.ref();
    const dateParts = { year: 0, month: 1, day: 2 };
    const timeParts = { hour: 0, minute: 1, second: 2 };
    const columns = () =>
      attrs.columnsType ?? (attrs.kind === "DatePicker" ? ["year", "month", "day"] : ["hour", "minute"]);
    const disabled = () => attrs.disabled === true || attrs.readonly === true;
    const options = () => optionList(attrs.columns ?? attrs.options);
    const labels = Vue.computed(() => {
      function find(items, value) {
        for (const item of items) {
          if (item.value === value) return String(item.text);
          const child = find(item.children ?? [], value);
          if (child !== undefined) return child;
        }
      }
      return asList(props.modelValue).map((v) => ({ value: v, text: find(options(), v) ?? String(v) }));
    });
    const set = (value) => {
      if (same(value, props.modelValue)) return;
      emit("update:modelValue", value);
      emit("change", value);
    };
    function close() {
      if (!show.value) return;
      show.value = false;
      emit("visibleChange", false);
    }
    function open() {
      if (show.value || disabled()) return;
      if (attrs.kind === "DatePicker" || attrs.kind === "TimePicker") {
        const date = attrs.kind === "DatePicker";
        const now = new Date();
        const pad = (n) => String(n).padStart(2, "0");
        const parts = date
          ? localDate(props.modelValue)
            ? String(props.modelValue).split(/[-/]/)
            : [String(now.getFullYear()), pad(now.getMonth() + 1), pad(now.getDate())]
          : props.modelValue
            ? String(props.modelValue).split(":")
            : ["00", "00", "00"];
        draft.value = columns().map((key) => parts[(date ? dateParts : timeParts)[key]]);
      } else draft.value = asList(props.modelValue);
      show.value = true;
      emit("visibleChange", true);
    }
    function remove(value) {
      if (disabled()) return;
      set(attrs.multiple ? asList(props.modelValue).filter((item) => item !== value) : null);
      emit("removeTag", value);
    }
    function dateValue(values) {
      const date = attrs.kind === "DatePicker";
      const prior = date
        ? localDate(props.modelValue)
          ? String(props.modelValue).split(/[-/]/)
          : ["", "01", "01"]
        : props.modelValue
          ? String(props.modelValue).split(":")
          : ["00", "00", "00"];
      columns().forEach((key, index) => {
        prior[(date ? dateParts : timeParts)[key]] = values[index];
      });
      return date ? prior.join("-") : prior.slice(0, columns().includes("second") ? 3 : 2).join(":");
    }
    function selectContent() {
      if (attrs.kind === "Cascader")
        return Vue.h(vant.Cascader, {
          title: attrs.title,
          options: options(),
          activeColor: attrs.activeColor,
          modelValue: props.modelValue ?? undefined,
          onChange: (event) =>
            emit(
              "expandChange",
              event.selectedOptions?.map((option) => option.value),
            ),
          onFinish: (event) => {
            set(event.value);
            close();
          },
          onClose: close,
        });
      if (attrs.kind === "Select" && attrs.multiple)
        return Vue.h("div", { class: "van-picker" }, [
          Vue.h("div", { class: "van-picker__toolbar" }, [
            Vue.h(vant.Button, { size: "small", onClick: close }, () => "取消"),
            Vue.h("strong", attrs.title ?? ""),
            Vue.h(
              vant.Button,
              {
                size: "small",
                type: "primary",
                onClick: () => {
                  set(draft.value);
                  close();
                },
              },
              () => "确认",
            ),
          ]),
          Vue.h(
            vant.CheckboxGroup,
            {
              modelValue: draft.value,
              "onUpdate:modelValue": (value) => {
                draft.value = value;
              },
            },
            () =>
              options().map((option) =>
                Vue.h(
                  vant.Cell,
                  { key: option.value, title: option.text },
                  {
                    rightIcon: () => Vue.h(vant.Checkbox, { name: option.value, disabled: option.disabled }),
                  },
                ),
              ),
          ),
        ]);
      const date = attrs.kind === "DatePicker";
      const time = attrs.kind === "TimePicker";
      const pickerProps = {
        title: attrs.title,
        modelValue: draft.value,
        visibleOptionNum: attrs.visibleOptionNum,
        "onUpdate:modelValue": (value) => {
          draft.value = value;
        },
        onCancel: close,
        onConfirm: ({ selectedValues }) => {
          set(date || time ? dateValue(selectedValues) : (selectedValues[0] ?? null));
          close();
        },
      };
      if (date)
        return Vue.h(vant.DatePicker, {
          ...pickerProps,
          columnsType: columns(),
          minDate: localDate(attrs.minDate),
          maxDate: localDate(attrs.maxDate),
          onChange: (event) => {
            emit("calendarChange", dateValue(event.selectedValues));
            // The first two wheels are the month/year panel on phones.
            if (columns()[event.columnIndex] !== "day") emit("panelChange", dateValue(event.selectedValues));
          },
        });
      if (time)
        return Vue.h(vant.TimePicker, {
          ...pickerProps,
          columnsType: columns(),
          minTime: attrs.minTime ?? undefined,
          maxTime: attrs.maxTime ?? undefined,
        });
      return Vue.h(vant.Picker, { ...pickerProps, columns: options() });
    }
    expose({ focus: () => input.value?.focus?.() });
    return () =>
      Vue.h("div", forwarded(attrs), [
        Vue.h(
          vant.Field,
          {
            ref: input,
            modelValue: labels.value.map((option) => option.text).join("、"),
            disabled: attrs.disabled,
            readonly: true,
            isLink: !disabled(),
            placeholder: attrs.placeholder,
            onClick: open,
            onKeydown: (event) => {
              if (event.key === "Enter" || event.key === " ") open();
            },
            onFocus: () => emit("focus"),
            onBlur: () => emit("blur"),
          },
          attrs.clearable && labels.value.length && !disabled()
            ? {
                rightIcon: () =>
                  Vue.h(
                    "button",
                    {
                      type: "button",
                      class: "autogo-icon-button",
                      "aria-label": "清空",
                      onClick: (event) => {
                        event.stopPropagation();
                        const prior = props.modelValue;
                        set(attrs.multiple ? [] : null);
                        if (attrs.kind === "Select") emit("clear");
                        else if (attrs.kind === "Cascader") emit("removeTag", prior);
                      },
                    },
                    [Vue.h(vant.Icon, { name: "clear" })],
                  ),
              }
            : undefined,
        ),
        attrs.kind === "Select" && attrs.multiple
          ? Vue.h(vant.Space, { wrap: true }, () =>
              labels.value.map((option) =>
                Vue.h(
                  vant.Tag,
                  { key: option.value, closeable: !disabled(), onClose: () => remove(option.value) },
                  () => option.text,
                ),
              ),
            )
          : null,
        Vue.h(
          vant.Popup,
          {
            show: show.value,
            position: "bottom",
            "onUpdate:show": (value) => {
              if (!value) close();
            },
          },
          () => selectContent(),
        ),
      ]);
  }

  function setupUpload(props, { attrs, emit }) {
    const handles = new WeakMap();
    const publish = (value) => emit("update:modelValue", value);
    function update(item, patch) {
      Object.assign(item, patch);
      publish([...list(props.modelValue)]);
    }
    function upload(item) {
      if (!attrs.action) return;
      let endpoint;
      try {
        endpoint = new URL(attrs.action, location.href);
      } catch {
        return;
      }
      if (!["http:", "https:"].includes(endpoint.protocol)) return;
      const handle = new XMLHttpRequest();
      let lastProgress = -1;
      const report = (progress) => {
        if (progress === lastProgress || !list(props.modelValue).some((file) => file.file === item.file)) return;
        lastProgress = progress;
        update(item, { status: "uploading", progress, message: progress + "%" });
        emit("progress", { name: item.file.name, progress });
      };
      const fail = () => {
        handles.delete(item.file);
        update(item, { status: "failed", message: "上传失败" });
        emit("error", { name: item.file.name, status: handle.status });
      };
      try {
        handle.open("POST", endpoint.href);
        for (const [key, value] of Object.entries(attrs.headers ?? {})) handle.setRequestHeader(key, String(value));
        const data = new FormData();
        for (const [key, value] of Object.entries(attrs.data ?? {})) data.append(key, String(value));
        data.append(attrs.uploadName || "file", item.file);
        handle.upload.onprogress = ({ lengthComputable, loaded, total }) => {
          if (lengthComputable && total) report(Math.round((100 * loaded) / total));
        };
        handle.upload.onload = () => report(100);
        handle.onerror = fail;
        handle.onload = () => {
          if (handle.status < 200 || handle.status >= 300) return fail();
          handles.delete(item.file);
          update(item, { status: "done", progress: 100, message: "" });
          emit("stateUpdate");
        };
        update(item, { status: "uploading", progress: 0, message: "上传中…" });
        handles.set(item.file, handle);
        handle.send(data);
      } catch {
        fail();
      }
    }
    return () =>
      Vue.h(vant.Uploader, {
        ...forwarded(attrs),
        modelValue: list(props.modelValue),
        disabled: attrs.disabled,
        accept: attrs.accept,
        maxSize: attrs.maxSize || Infinity,
        maxCount: attrs.maxCount || Infinity,
        multiple: attrs.multiple,
        beforeRead: (files) => {
          const remaining = (attrs.maxCount || Infinity) - list(props.modelValue).length;
          if (asList(files).length > remaining) emit("oversize", asList(files).slice(remaining));
          return remaining > 0;
        },
        "onUpdate:modelValue": publish,
        afterRead: (files) => {
          emit("change");
          void Vue.nextTick(() => {
            asList(files).forEach((item) => {
              if (list(props.modelValue).some((file) => file.file === item.file)) upload(item);
            });
          });
        },
        onDelete: (item) => {
          if (item.file) {
            handles.get(item.file)?.abort();
            handles.delete(item.file);
          }
          emit("delete", item);
          emit("change");
        },
        onClickPreview: (item) => emit("clickPreview", item),
        onOversize: (items) => emit("oversize", items),
      });
  }

  function setupTabs(_props, { attrs, emit, slots }) {
    const extra = Vue.ref([]);
    const removed = Vue.ref([]);
    const selected = Vue.ref(attrs.active);
    let editing = false;
    Vue.watch(
      () => attrs.active,
      (value) => {
        selected.value = value;
      },
      { flush: "sync" },
    );
    function flatten(nodes) {
      return list(nodes).flatMap((node) =>
        node.type === Vue.Fragment
          ? flatten(node.children)
          : node.type === Vue.Comment || node.type === Vue.Text
            ? []
            : [node],
      );
    }
    function activate(name) {
      if (name === selected.value) return;
      selected.value = name;
      emit("activeUpdate", name);
      emit("change", name);
    }
    return () => {
      const tabs = flatten(slots.default?.()).concat(extra.value.map((tab) => Vue.h(vant.Tab, tab)));
      const names = tabs.map((tab, i) => tab.props?.name ?? i);
      const visible = tabs.flatMap((tab, i) =>
        removed.value.includes(names[i]) ? [] : [Vue.cloneVNode(tab, { key: tab.key ?? names[i], name: names[i] })],
      );
      const active = selected.value ?? visible[0]?.props?.name;
      const edit = async (add) => {
        if (attrs.disabled || editing || (!add && visible.length < 2)) return;
        editing = true;
        try {
          if (add) {
            let index = 1;
            while (names.includes("tab" + index)) index++;
            const name = "tab" + index;
            extra.value = [...extra.value, { name, title: "标签页 " + index }];
            await Vue.nextTick();
            activate(name);
            emit("tabAdd", name);
            emit("edit", { action: "add", name });
          } else {
            const next = visible.find((tab) => tab.props?.name !== active)?.props?.name;
            removed.value = [...removed.value, active];
            await Vue.nextTick();
            activate(next);
            emit("tabRemove", active);
            emit("edit", { action: "remove", name: active });
          }
          await Vue.nextTick();
        } finally {
          editing = false;
        }
      };
      const {
        addable,
        closable,
        active: _active,
        class: _class,
        id: _id,
        style: _style,
        formCreateInject,
        ...settings
      } = attrs;
      return Vue.h("div", forwarded(attrs), [
        Vue.h(
          vant.Tabs,
          {
            ...settings,
            active,
            "onUpdate:active": (name) => {
              if (!attrs.disabled && !editing) activate(name);
            },
            onClickTab: (event) => {
              if (!event.disabled && !attrs.disabled) emit("clickTab", event.name);
            },
          },
          () => visible,
        ),
        addable || closable
          ? Vue.h(vant.Space, {}, () => [
              addable
                ? Vue.h(
                    vant.Button,
                    { size: "mini", disabled: attrs.disabled, onClick: () => edit(true) },
                    () => "添加标签页",
                  )
                : null,
              closable
                ? Vue.h(
                    vant.Button,
                    { size: "mini", disabled: attrs.disabled || visible.length < 2, onClick: () => edit(false) },
                    () => "关闭当前标签页",
                  )
                : null,
            ])
          : null,
      ]);
    };
  }

  function setupCalendar(props, { attrs, emit }) {
    const show = Vue.ref(false);
    const format = (date) =>
      date instanceof Date
        ? [
            date.getFullYear(),
            String(date.getMonth() + 1).padStart(2, "0"),
            String(date.getDate()).padStart(2, "0"),
          ].join("-")
        : date;
    const pass = ["select", "unselect", "overRange", "clickSubtitle", "clickDisabledDate"];
    return () => {
      const arrayValue = attrs.type === "range" || attrs.type === "multiple";
      const date = arrayValue ? asList(props.modelValue).map(localDate).filter(Boolean) : localDate(props.modelValue);
      return Vue.h("div", forwarded(attrs), [
        Vue.h(
          vant.Field,
          {
            modelValue: asList(props.modelValue).join(" - "),
            readonly: true,
            isLink: !attrs.disabled,
            disabled: attrs.disabled,
            placeholder: attrs.placeholder,
            onClick: () => {
              if (!attrs.disabled) show.value = true;
            },
          },
          attrs.clearable && asList(props.modelValue).length && !attrs.disabled
            ? {
                rightIcon: () =>
                  Vue.h(
                    "button",
                    {
                      type: "button",
                      "aria-label": "清空",
                      onClick: (event) => {
                        event.stopPropagation();
                        emit("update:modelValue", arrayValue ? [] : "");
                      },
                    },
                    [Vue.h(vant.Icon, { name: "clear" })],
                  ),
              }
            : undefined,
        ),
        Vue.h(
          vant.Popup,
          {
            show: show.value,
            position: "bottom",
            closeable: true,
            style: { height: "min(85dvh, 600px)" },
            "onUpdate:show": (value) => {
              show.value = value;
            },
            onOpen: () => emit("open"),
            onOpened: () => emit("opened"),
            onClose: () => emit("close"),
            onClosed: () => emit("closed"),
          },
          () =>
            Vue.h(vant.Calendar, {
              ...Object.fromEntries(
                pass.map((event) => [
                  "on" + event[0].toUpperCase() + event.slice(1),
                  (...args) => emit(event, ...args),
                ]),
              ),
              defaultDate: attrs.type === "range" && date.length !== 2 ? null : (date ?? null),
              minDate: localDate(attrs.minDate),
              maxDate: localDate(attrs.maxDate),
              title: attrs.title,
              type: attrs.type,
              poppable: false,
              style: { height: "100%" },
              switchMode: attrs.switchMode,
              maxRange: attrs.maxRange || undefined,
              allowSameDay: attrs.allowSameDay,
              showConfirm: attrs.showConfirm ?? true,
              onMonthShow: (month) => {
                if (show.value) emit("monthShow", format(month.date));
              },
              onPanelChange: (details) => emit("panelChange", format(details.date)),
              onConfirm: (value) => {
                const data = Array.isArray(value) ? value.map(format) : format(value);
                emit("update:modelValue", data);
                emit("confirm", data);
                show.value = false;
              },
            }),
        ),
      ]);
    };
  }

  function setupTable(props, { attrs, emit }) {
    const instances = new Map();
    const copies = new Map();
    const rows = () => list(props.modelValue);
    const reportRows = (next) => {
      if (same(next, rows())) return;
      emit("update:modelValue", next);
      emit("change", next);
    };
    function rulesFor(rowIndex, column, columnIndex) {
      // Clone only plain rule data; event functions must retain their closures.
      const clone = (value) =>
        Array.isArray(value)
          ? value.map(clone)
          : value && typeof value === "object"
            ? Object.fromEntries(Object.entries(value).map(([key, item]) => [key, clone(item)]))
            : value;
      const key = rowIndex + ":" + (column.id ?? columnIndex);
      if (!copies.has(key)) copies.set(key, clone(column.rule ?? []));
      return copies.get(key);
    }
    function register(row, col, instance) {
      const key = row + ":" + col;
      if (instances.get(key) === instance) return;
      instances.set(key, instance);
      rowContext.set(instance, row);
      updateViews();
    }
    function updateViews() {
      const views = rows().map((_, idx) => ({
        getRule(key) {
          return instanceFor(idx, key)?.getRule(key);
        },
        el(key) {
          return instanceFor(idx, key)?.el(key);
        },
        getValue(key) {
          return instanceFor(idx, key)?.getValue(key);
        },
        setValue(key, val) {
          const instance = instanceFor(idx, key);
          if (!instance) return;
          instance.setValue(key, val);
          instance.refresh();
        },
        getSubForm(key) {
          return instanceFor(idx, key)?.getSubForm(key);
        },
        focus(key) {
          return instanceFor(idx, key)?.focus(key);
        },
        updateRule(key, val) {
          return instanceFor(idx, key)?.updateRule(key, val);
        },
        mergeRule(key, val) {
          return instanceFor(idx, key)?.mergeRule(key, val);
        },
        required(val, key) {
          return instanceFor(idx, key)?.required(val, key);
        },
        display(val, key) {
          return instanceFor(idx, key)?.display(val, key);
        },
        hidden(val, key) {
          return instanceFor(idx, key)?.hidden(val, key);
        },
        sync(key) {
          return instanceFor(idx, key)?.sync(key);
        },
        contains: (source) => rowContext.get(source) === idx,
      }));
      const parent = attrs.formCreateInject;
      if (parent) {
        const api = Vue.toRaw(parent.api);
        if (!tableRows.has(api)) tableRows.set(api, new Map());
        tableRows.get(api).set(parent.field, views);
      }
    }
    Vue.watch(
      () => rows().length,
      (count) => {
        for (const key of instances.keys()) if (+key.split(":")[0] >= count) instances.delete(key);
        for (const key of copies.keys()) if (+key.split(":")[0] >= count) copies.delete(key);
        updateViews();
      },
    );
    function instanceFor(index, id) {
      return [...instances].find(([key, instance]) => key.startsWith(index + ":") && instance?.getRule(id))?.[1];
    }
    return () => {
      const columns = list(attrs.columns);
      const visible = columns.flatMap((column, index) => (column.hidden ? [] : [{ column, index }]));
      return Vue.h("div", { ...forwarded(attrs), class: [attrs.class, "autogo-table"] }, [
        Vue.h("table", { class: "_fc-tf-table" }, [
          Vue.h("thead", [
            Vue.h("tr", [
              attrs.showIndex !== false ? Vue.h("th", "#") : null,
              ...visible.map(({ column }) =>
                Vue.h(
                  "th",
                  {
                    key: column.id,
                    class: column.class,
                    style: { ...column.style, textAlign: column.align },
                    onClick: () => {
                      const c = byId.get(column.id);
                      if (c && !column.disabled) dispatch(c, "click");
                    },
                  },
                  String(column.label ?? "") + (column.required ? " *" : ""),
                ),
              ),
              attrs.deletable !== false && !attrs.disabled ? Vue.h("th", "操作") : null,
            ]),
          ]),
          Vue.h(
            "tbody",
            rows().map((row, rowIndex) =>
              Vue.h("tr", { key: rowIndex }, [
                attrs.showIndex !== false ? Vue.h("td", String(rowIndex + 1)) : null,
                ...visible.map(({ column, index }) =>
                  Vue.h("td", { key: column.id ?? index }, [
                    Vue.h(form, {
                      rule: rulesFor(rowIndex, column, index),
                      modelValue: row,
                      disabled: attrs.disabled,
                      inFor: true,
                      extendOption: true,
                      option: { submitBtn: false, resetBtn: false },
                      "onUpdate:api": (next) => register(rowIndex, index, next),
                      "onUpdate:modelValue": (next) => {
                        const updated = { ...rows()[rowIndex], ...next };
                        reportRows(rows().map((item, i) => (rowIndex === i ? updated : item)));
                      },
                    }),
                  ]),
                ),
                attrs.deletable !== false && !attrs.disabled
                  ? Vue.h("td", [
                      Vue.h(
                        vant.Button,
                        {
                          size: "mini",
                          disabled: rows().length <= (attrs.min ?? 0),
                          onClick: () => {
                            reportRows(rows().filter((_, index) => index !== rowIndex));
                            emit("delete", rowIndex, row);
                          },
                        },
                        () => "删除",
                      ),
                    ])
                  : null,
              ]),
            ),
          ),
        ]),
        attrs.addable !== false && !attrs.disabled
          ? Vue.h(
              vant.Button,
              {
                size: "small",
                disabled: attrs.max > 0 && rows().length >= attrs.max,
                onClick: () => {
                  const index = rows().length;
                  reportRows([...rows(), {}]);
                  emit("add", index);
                },
              },
              () => "添加",
            )
          : null,
      ]);
    };
  }

  registerWidget(
    "autogoCalendar",
    [
      "select",
      "confirm",
      "open",
      "close",
      "opened",
      "closed",
      "unselect",
      "monthShow",
      "overRange",
      "clickSubtitle",
      "clickDisabledDate",
      "panelChange",
    ],
    setupCalendar,
  );
  registerWidget("autogoTable", ["change", "add", "delete"], setupTable);
  registerWidget(
    "autogoPicker",
    ["change", "visibleChange", "removeTag", "clear", "blur", "focus", "expandChange", "calendarChange", "panelChange"],
    setupPicker,
  );
  registerWidget(
    "autogoUpload",
    ["change", "delete", "clickPreview", "error", "progress", "oversize", "stateUpdate"],
    setupUpload,
  );
  registerWidget("autogoTabs", ["clickTab", "change", "activeUpdate", "tabRemove", "tabAdd", "edit"], setupTabs);

  visit(rules);

  Vue.createApp({
    render: () =>
      Vue.h(form, {
        rule: rules,
        option: { ...options, submitBtn: false, resetBtn: false },
        "onUpdate:api": (next) => {
          api = next;
          send();
        },
      }),
    mounted() {
      void Vue.nextTick(() => {
        ready = true;
        send();
      });
    },
  })
    .use(vant)
    .use(formCreateMobile)
    .mount("#app");

  function setProperty(c, spec, value) {
    const id = target(c);
    const api = scope(c);
    const rule = getRule(c);
    if (!rule || !api) return;
    if (c.column !== undefined) {
      const owner = byId.get(c.owner);
      const columns = [...getRule(owner).props.columns];
      const current = { ...columns[c.column] };
      if (spec.source === "visible") current.hidden = !value;
      else if (spec.key === "width" || spec.key === "color") current.style = { ...current.style, [spec.key]: value };
      else if (spec.key) current[spec.key] = value;
      columns[c.column] = current;
      api.mergeRule(target(owner), { props: { columns } });
      api.sync(target(owner));
      return;
    }
    switch (spec.source) {
      case "prop": {
        if (c.type === "TableForm" && spec.key === "columns") {
          const previous = rule.props?.columns ?? [];
          value = list(value)
            .filter((column) => column && typeof column === "object")
            .map((column, index) => ({
              id: previous[index]?.id,
              label: typeof column.label === "string" ? column.label : "",
              align: ["left", "center", "right"].includes(column.align) ? column.align : "",
              required: column.required === true,
              hidden: column.hidden === true,
              style: { width: column.style?.width, color: column.style?.color },
              rule: previous[index]?.rule ?? [],
            }));
        }
        if (textTypes.has(c.type) && spec.key === "maxlength" && value < 0) {
          const props = { ...rule.props };
          delete props.maxlength;
          api.updateRule(id, { props });
        } else {
          api.mergeRule(id, { props: { [spec.key]: value } });
        }
        if (c.type === "Slider" && ["range", "min", "max", "step"].includes(spec.key)) {
          const props = getRule(c).props;
          api.setValue(c.field, sliderValue(api.getValue(c.field), props));
        }
        break;
      }
      case "rule":
        if (spec.key === "$required") api.required(value, id);
        else api.updateRule(id, { [spec.key]: value });
        break;
      case "visible":
        api.display(true, id);
        api.hidden(!value, id);
        break;
      case "text":
        api.updateRule(id, { children: [value] });
        break;
      case "html":
        api.mergeRule(id, { props: { innerHTML: safeMarkup(value) } });
        break;
      case "style":
        api.updateRule(id, { style: { ...rule.style, [spec.key]: value } });
        break;
      case "value":
        api.setValue(c.field, value);
        break;
      case "textValue": {
        const limit = rule.props?.maxlength ?? -1;
        const text = limit >= 0 ? Array.from(value).slice(0, limit).join("") : value;
        api.setValue(c.field, text);
        committedText.set(rule, text);
        if (c.owner)
          void Vue.nextTick(() => {
            // The nested FormCreate model can commit before Vant refreshes an already focused field.
            // Repair only the native view; the form value is already authoritative, so no input event.
            const root = api.el?.(id)?.$el ?? api.el?.(id);
            const input = root?.querySelector?.("input.van-field__control, textarea.van-field__control");
            const current = textValue(c);
            if (input && input.value !== current) {
              const { selectionStart, selectionEnd } = input;
              input.value = current;
              if (document.activeElement === input && selectionStart != null && selectionEnd != null)
                input.setSelectionRange(
                  Math.min(selectionStart, current.length),
                  Math.min(selectionEnd, current.length),
                );
            }
          });
        break;
      }
      case "sliderValue":
        api.setValue(c.field, sliderValue(value, rule.props));
        break;
      case "sliderRange":
        api.mergeRule(id, { props: { range: true } });
        api.setValue(c.field, sliderValue(value, { ...rule.props, range: true }));
        break;
    }
    api.sync(id);
  }

  function setMessage(message) {
    const props = message.props;
    if (message.id.startsWith(propertyPrefix)) {
      const [id, name] = message.id.slice(propertyPrefix.length).split(":");
      const c = byId.get(id);
      if (!c || !Object.hasOwn(properties[c.type], name) || typeof props.value !== "string") return;
      let value;
      try {
        value = JSON.parse(props.value);
      } catch {
        return;
      }
      const spec = properties[c.type][name];
      const valid =
        spec.go === "map[string]any"
          ? value && typeof value === "object" && !Array.isArray(value)
          : spec.go === "[2]float64"
            ? Array.isArray(value) && value.length === 2 && value.every(Number.isFinite)
            : spec.go === "any"
              ? true
              : spec.go === "[]any"
                ? Array.isArray(value) || value === null
                : spec.go === "[]string"
                  ? value === null || (Array.isArray(value) && value.every((v) => typeof v === "string"))
                  : spec.go === "bool"
                    ? typeof value === "boolean"
                    : spec.go === "string"
                      ? typeof value === "string"
                      : Number.isFinite(value);
      if (valid) setProperty(c, spec, value === null && spec.go.startsWith("[]") ? [] : value);
      return;
    }
    const c = byId.get(message.id);
    if (!c) return;
    const specs = properties[c.type];
    if (typeof props.text === "string" && specs.Text) setProperty(c, specs.Text, props.text);
    if (typeof props.enabled === "boolean") setProperty(c, specs.Disabled, !props.enabled);
    if (typeof props.visible === "boolean") setProperty(c, specs.Visible, props.visible);
    if (textTypes.has(c.type) && typeof props.value === "string") setProperty(c, specs.Text, props.value);
  }

  socket?.addEventListener("message", async ({ data }) => {
    const message = JSON.parse(data);
    if (message.op === "init") {
      bindings = message.bindings ?? {};
      incremental = message.partial === true;
      send();
    } else if (message.op === "close") {
      bindings = null;
      api?.disabled(true);
      window.dispatchEvent(new Event("autogo-ui-close"));
    } else if (["set", "focus"].includes(message.op) && api) {
      applying++;
      const changedId = message.id.startsWith(propertyPrefix)
        ? message.id.slice(propertyPrefix.length).split(":")[0]
        : message.id;
      try {
        if (message.op === "focus") {
          const c = byId.get(message.id);
          if (c) scope(c)?.focus(target(c));
        } else setMessage(message);
        await Vue.nextTick();
      } finally {
        applying--;
        applied = Math.max(applied, message.rev ?? 0);
        send("", "", changedId);
        const owner = byId.get(changedId)?.owner;
        if (owner) send("", "", owner);
      }
    }
  });
  socket?.addEventListener("close", () => {
    bindings = null;
  });
})();
