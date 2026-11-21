// AutoAgent SDK 文档侧边栏：搜索 + 包/方法列表 + 详情。
// 数据来自同目录 data.json（构建时由 gen-sdk-docs.py 从公开壳生成）。
(async function () {
  const listEl = document.getElementById("list");
  const detailEl = document.getElementById("detail");
  const searchEl = document.getElementById("search");
  const totalEl = document.getElementById("total");
  const countEl = document.getElementById("count");

  let data = { packages: [] };
  try {
    const res = await fetch("data.json", { cache: "no-store" });
    data = await res.json();
  } catch (e) {
    listEl.innerHTML = '<div class="empty">读取 data.json 失败：' + String(e) + "</div>";
    return;
  }

  const packages = data.packages || [];
  const totalMethods = packages.reduce((n, p) => n + (p.count || p.methods.length), 0);
  countEl.textContent = "包目录";
  totalEl.textContent = packages.length + " 包 / " + totalMethods + " 方法";

  const openPkgs = new Set();

  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  }

  function methodMatches(m, q) {
    return (m.name || "").toLowerCase().includes(q) || (m.doc || "").toLowerCase().includes(q);
  }

  function render() {
    const q = searchEl.value.trim().toLowerCase();
    listEl.innerHTML = "";
    let shown = 0;

    for (const p of packages) {
      const methods = q ? (p.methods || []).filter((m) => methodMatches(m, q)) : p.methods || [];
      if (q && methods.length === 0) continue;
      shown += methods.length;

      const open = q ? true : openPkgs.has(p.name);
      const pkg = document.createElement("div");
      pkg.className = "pkg" + (open ? " open" : "");

      const row = document.createElement("div");
      row.className = "row";
      row.innerHTML =
        '<span class="caret">' + (open ? "▾" : "▸") + "</span>" +
        '<span class="name pkgname">' + esc(p.name) + "</span>" +
        '<span class="desc">' + esc(p.summary || "") + "</span>" +
        '<span class="badge">' + (p.count || p.methods.length) + "</span>";
      row.addEventListener("click", () => {
        if (openPkgs.has(p.name)) openPkgs.delete(p.name);
        else openPkgs.add(p.name);
        render();
      });
      pkg.appendChild(row);

      const box = document.createElement("div");
      box.className = "methods";
      for (const m of methods) {
        const item = document.createElement("div");
        item.className = "method";
        item.innerHTML =
          '<div class="row"><span class="name">' + esc(m.name) + "</span>" +
          '<span class="desc">' + esc(m.summary || "") + "</span></div>";
        item.querySelector(".row").addEventListener("click", () => showDetail(p, m));
        box.appendChild(item);
      }
      pkg.appendChild(box);
      listEl.appendChild(pkg);
    }

    if (shown === 0) {
      listEl.innerHTML = '<div class="empty">没有匹配的方法</div>';
    }
  }

  function showDetail(pkg, m) {
    detailEl.hidden = false;
    detailEl.innerHTML =
      "<h3>" + esc(pkg.name) + "." + esc(m.name) + "</h3>" +
      "<pre>" + esc(m.sig || "") + "</pre>" +
      "<p>" + esc(m.doc || m.summary || "（无说明）").replace(/\n/g, "<br>") + "</p>" +
      '<p class="hint">点击下面的按钮把 import 路径复制到剪贴板</p>' +
      '<pre id="imp">import "github.com/TuCoke/agov-sdk/' + esc(pkg.name) + '"</pre>';
    detailEl.querySelector("#imp").addEventListener("click", async () => {
      const text = 'import "github.com/TuCoke/agov-sdk/' + pkg.name + '"';
      try {
        await navigator.clipboard.writeText(text);
        detailEl.querySelector(".hint").textContent = "已复制 import 路径";
      } catch (e) {
        detailEl.querySelector(".hint").textContent = "复制失败：" + String(e);
      }
    });
  }

  let timer = null;
  searchEl.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(render, 120);
  });

  render();
  searchEl.focus();
})();
