// repowiki html の図の閲覧。ページに埋め込んだ図のデータを Mermaid で描き、
// 拡大縮小と移動、ノードのクリックでのリンクの表示、近傍だけの描き直しを行う。
// 外部の資源は読まない。Mermaid の版に結び付く部分は findNodeElements と renderSource の二か所に閉じ込める。
(function () {
  "use strict";

  // 図の操作のラベル。ページの lang が ja なら日本語、それ以外なら英語にする。二つの表は同じキーを持つ（Go のテストで確かめている）。
  var labelTables = {
    ja: {
      resetView: "元の表示に戻す",
      oneHop: "1 辺の近傍",
      twoHops: "2 辺の近傍",
      whole: "全体の図に戻す",
      hintNodes: "ホイールで拡大縮小、ドラッグで移動、ノードのクリックでリンクを表示",
      hintStatic: "ホイールで拡大縮小、ドラッグで移動（この図はノードの情報がない）",
      source: "ソース",
      page: "説明のページ",
      failed: "図を描けなかった: "
    },
    en: {
      resetView: "Reset view",
      oneHop: "Within 1 edge",
      twoHops: "Within 2 edges",
      whole: "Show the whole diagram",
      hintNodes: "Scroll to zoom, drag to pan, click a node to show its links",
      hintStatic: "Scroll to zoom, drag to pan (this diagram has no node data)",
      source: "Source",
      page: "Description page",
      failed: "Could not draw the diagram: "
    }
  };
  var labels = document.documentElement.lang === "ja" ? labelTables.ja : labelTables.en;

  var counter = 0;

  // renderSource は記述を描いて SVG の要素を返す。描画の呼び出しはここ一か所にまとめる
  // （大きなグラフ向けの配置に差し替える場合の差し替え点）。
  function renderSource(source) {
    counter += 1;
    return window.mermaid.render("repowiki-diagram-" + counter, source).then(function (out) {
      var holder = document.createElement("div");
      holder.innerHTML = out.svg;
      return holder.querySelector("svg");
    });
  }

  // findNodeElements は、図の種類ごとの規則で、図の中の名前（n0、e0、c0、p0）に対応する SVG の要素を返す。
  // Mermaid 11.17.2 の SVG の構造に合わせている。版を上げるときは assets/README.md の手順で確かめる。
  function findNodeElements(kind, svg, alias) {
    var out = [];
    var re;
    var all;
    var i;
    switch (kind) {
      case "flowchart":
        re = new RegExp("(^|-)flowchart-" + alias + "-\\d+$");
        all = svg.querySelectorAll("g.node");
        break;
      case "classDiagram":
        re = new RegExp("(^|-)classId-" + alias + "-\\d+$");
        all = svg.querySelectorAll("g.node");
        break;
      case "erDiagram":
        re = new RegExp("(^|-)entity-" + alias + "(-|$)");
        all = svg.querySelectorAll("g");
        break;
      case "sequenceDiagram":
        all = svg.querySelectorAll("[name]");
        for (i = 0; i < all.length; i++) {
          if (all[i].getAttribute("name") === alias) {
            out.push(all[i].closest("g") || all[i]);
          }
        }
        return out;
      default:
        return out;
    }
    for (i = 0; i < all.length; i++) {
      if (re.test(all[i].id)) {
        out.push(all[i]);
      }
    }
    return out;
  }

  // selectLines は、残す名前の集合から、近傍の記述にする行を順番を保って選ぶ。
  // internal/render/mermaid の Diagram.Select と同じ規則（Go のテストが基準）。
  function selectLines(data, keep) {
    var parent = {};
    var groups = {};
    (data.groups || []).forEach(function (g) { parent[g.alias] = g.parent || ""; });
    function mark(g) {
      while (g && !groups[g]) {
        groups[g] = true;
        g = parent[g];
      }
    }
    data.nodes.forEach(function (n) { if (keep[n.alias]) { mark(n.group || ""); } });
    (data.groups || []).forEach(function (g) { if (keep[g.alias]) { mark(g.alias); } });
    function kept(a) { return !!(keep[a] || groups[a]); }
    return data.lines.filter(function (l) {
      if (l.node) { return !!keep[l.node]; }
      if (l.from || l.to) { return kept(l.from) && kept(l.to); }
      if (l.group) { return !!groups[l.group]; }
      return true;
    });
  }

  // neighbourhood は、選んだ名前から辺を depth 本まで辿れる名前の集合を返す（向きは問わない）。
  function neighbourhood(data, start, depth) {
    var adj = {};
    data.lines.forEach(function (l) {
      if (l.from && l.to) {
        (adj[l.from] = adj[l.from] || []).push(l.to);
        (adj[l.to] = adj[l.to] || []).push(l.from);
      }
    });
    var keep = {};
    keep[start] = true;
    var frontier = [start];
    for (var d = 0; d < depth; d++) {
      var next = [];
      frontier.forEach(function (a) {
        (adj[a] || []).forEach(function (b) {
          if (!keep[b]) {
            keep[b] = true;
            next.push(b);
          }
        });
      });
      frontier = next;
    }
    return keep;
  }

  function join(lines) {
    return lines.map(function (l) { return l.text; }).join("\n") + "\n";
  }

  function button(label, onClick) {
    var b = document.createElement("button");
    b.type = "button";
    b.textContent = label;
    b.addEventListener("click", onClick);
    return b;
  }

  function link(text, href) {
    var a = document.createElement("a");
    a.textContent = text;
    a.href = href;
    return a;
  }

  // PanZoom は SVG の viewBox を書き換えて、ホイールでの拡大縮小、ドラッグでの移動、元に戻す操作を行う。
  function PanZoom(canvas) {
    this.canvas = canvas;
    this.svg = null;
    this.origin = null;
    var self = this;
    var drag = null;
    canvas.addEventListener("wheel", function (e) {
      if (!self.svg) { return; }
      e.preventDefault();
      var vb = self.viewBox();
      var rect = self.svg.getBoundingClientRect();
      var px = vb.x + (e.clientX - rect.left) / rect.width * vb.w;
      var py = vb.y + (e.clientY - rect.top) / rect.height * vb.h;
      var f = e.deltaY > 0 ? 1.15 : 1 / 1.15;
      self.set({ x: px - (px - vb.x) * f, y: py - (py - vb.y) * f, w: vb.w * f, h: vb.h * f });
    }, { passive: false });
    canvas.addEventListener("pointerdown", function (e) {
      if (!self.svg || e.button !== 0) { return; }
      // ポインタの捕捉はドラッグが始まってからにする（押した時点で捕捉すると、ノードの click がキャンバスに向かう）
      drag = { x: e.clientX, y: e.clientY, vb: self.viewBox(), moved: false };
      self.justDragged = false;
    });
    canvas.addEventListener("pointermove", function (e) {
      if (!drag) { return; }
      var dx = e.clientX - drag.x;
      var dy = e.clientY - drag.y;
      if (!drag.moved && Math.abs(dx) + Math.abs(dy) < 4) { return; }
      if (!drag.moved) {
        drag.moved = true;
        canvas.setPointerCapture(e.pointerId);
      }
      canvas.classList.add("dragging");
      var rect = self.svg.getBoundingClientRect();
      var scale = Math.max(drag.vb.w / rect.width, drag.vb.h / rect.height);
      self.set({ x: drag.vb.x - dx * scale, y: drag.vb.y - dy * scale, w: drag.vb.w, h: drag.vb.h });
    });
    function end(e) {
      if (!drag) { return; }
      self.justDragged = drag.moved;
      drag = null;
      canvas.classList.remove("dragging");
      if (canvas.hasPointerCapture(e.pointerId)) { canvas.releasePointerCapture(e.pointerId); }
    }
    canvas.addEventListener("pointerup", end);
    canvas.addEventListener("pointercancel", end);
  }
  PanZoom.prototype.attach = function (svg) {
    this.svg = svg;
    var vb = svg.viewBox && svg.viewBox.baseVal;
    if (!vb || !vb.width) {
      var bb = svg.getBBox();
      vb = { x: bb.x, y: bb.y, width: bb.width, height: bb.height };
    }
    this.origin = { x: vb.x, y: vb.y, w: vb.width, h: vb.height };
    svg.removeAttribute("width");
    svg.removeAttribute("height");
    svg.style.maxWidth = "none";
    this.set(this.origin);
  };
  PanZoom.prototype.viewBox = function () {
    var v = this.svg.viewBox.baseVal;
    return { x: v.x, y: v.y, w: v.width, h: v.height };
  };
  PanZoom.prototype.set = function (v) {
    this.svg.setAttribute("viewBox", [v.x, v.y, v.w, v.h].join(" "));
  };
  PanZoom.prototype.reset = function () {
    if (this.origin) { this.set(this.origin); }
  };

  // setupDiagram は一つの図の要素を組み立てる。
  function setupDiagram(fig) {
    var script = fig.querySelector("script.diagram-data");
    var data;
    try {
      data = JSON.parse(script.textContent);
    } catch (err) {
      fig.classList.add("failed");
      return;
    }
    var interactive = data.interactive && data.nodes && data.nodes.length > 0;
    var neighbourOK = interactive && data.kind !== "sequenceDiagram";
    var byAlias = {};
    (data.nodes || []).forEach(function (n) { byAlias[n.alias] = n; });

    var toolbar = document.createElement("div");
    toolbar.className = "toolbar";
    var canvas = document.createElement("div");
    canvas.className = "canvas";
    var info = document.createElement("div");
    info.className = "info";
    fig.insertBefore(toolbar, script);
    fig.insertBefore(canvas, script);
    if (interactive) { fig.insertBefore(info, script); }

    var pz = new PanZoom(canvas);
    var selected = null;
    var current = data.source;

    var resetView = button(labels.resetView, function () { pz.reset(); });
    toolbar.appendChild(resetView);
    var hop1, hop2, whole;
    if (neighbourOK) {
      hop1 = button(labels.oneHop, function () { if (selected) { draw(join(selectLines(data, neighbourhood(data, selected, 1)))); } });
      hop2 = button(labels.twoHops, function () { if (selected) { draw(join(selectLines(data, neighbourhood(data, selected, 2)))); } });
      whole = button(labels.whole, function () { draw(data.source); });
      toolbar.appendChild(hop1);
      toolbar.appendChild(hop2);
      toolbar.appendChild(whole);
    }
    var hint = document.createElement("span");
    hint.className = "hint";
    hint.textContent = interactive ? labels.hintNodes : labels.hintStatic;
    toolbar.appendChild(hint);

    function updateButtons() {
      if (!neighbourOK) { return; }
      hop1.disabled = hop2.disabled = !selected;
      whole.disabled = current === data.source;
    }

    function showInfo(n) {
      info.textContent = "";
      if (!n) { return; }
      var label = document.createElement("span");
      label.className = "label";
      label.textContent = n.label;
      info.appendChild(label);
      if (n.source) { info.appendChild(link(labels.source, n.source)); }
      if (n.page) { info.appendChild(link(labels.page, n.page)); }
    }

    function bindNodes(svg) {
      if (!interactive) { return; }
      data.nodes.forEach(function (n) {
        findNodeElements(data.kind, svg, n.alias).forEach(function (el) {
          el.setAttribute("data-alias", n.alias);
          el.addEventListener("click", function (e) {
            if (pz.justDragged) { pz.justDragged = false; return; }
            e.stopPropagation();
            var prev = svg.querySelectorAll(".selected");
            for (var i = 0; i < prev.length; i++) { prev[i].classList.remove("selected"); }
            findNodeElements(data.kind, svg, n.alias).forEach(function (x) { x.classList.add("selected"); });
            selected = n.alias;
            showInfo(byAlias[n.alias]);
            updateButtons();
          });
        });
      });
    }

    function draw(source) {
      return renderSource(source).then(function (svg) {
        canvas.textContent = "";
        canvas.appendChild(svg);
        current = source;
        pz.attach(svg);
        bindNodes(svg);
        if (selected) {
          findNodeElements(data.kind, svg, selected).forEach(function (x) { x.classList.add("selected"); });
        }
        updateButtons();
      }).catch(function (err) {
        fig.classList.add("failed");
        hint.textContent = labels.failed + err;
      });
    }

    updateButtons();
    return draw(data.source);
  }

  // setupNav は、狭い画面でのページの一覧の開け閉めと、一覧の中で今のページが見える位置への移動を行う。
  function setupNav() {
    var nav = document.getElementById("site-nav");
    var btn = document.querySelector(".nav-toggle");
    if (btn && nav) {
      btn.addEventListener("click", function () {
        var open = document.body.classList.toggle("nav-open");
        btn.setAttribute("aria-expanded", open ? "true" : "false");
      });
      nav.addEventListener("click", function (e) {
        if (e.target.closest("a")) { document.body.classList.remove("nav-open"); }
      });
    }
    var cur = nav && nav.querySelector("li.current > a");
    if (cur && nav.scrollHeight > nav.clientHeight) {
      nav.scrollTop = cur.offsetTop - nav.clientHeight / 3;
    }
  }

  // EVIDENCE_KEY は、印と根拠を見せるかの選択を保存する localStorage のキー。
  // ページの head のスクリプト（htmlview.go の evidenceScript）と同じキーを使う（Go のテストで確かめている）。
  var EVIDENCE_KEY = "repowiki.evidence";

  // setupEvidenceToggle は、LLM の判断と文書の記載の印、根拠のリンクの列を見せるか隠すかを、上の帯のボタンで切り替える。
  // 選んだ状態は localStorage に保存し、ほかのページとほかのタブにも効かせる。初めの状態は head のスクリプトが決めている。
  function setupEvidenceToggle() {
    var btn = document.querySelector(".evidence-toggle");
    var root = document.documentElement;
    if (!btn || !root.hasAttribute("data-evidence")) { return; }
    // 切り替えるものがないページ（ページの一覧など）ではボタンを出さない
    if (!document.querySelector("main .mark-judgment, main .mark-doc, main .basis-links")) {
      btn.hidden = true;
      return;
    }
    function apply(shown) {
      root.setAttribute("data-evidence", shown ? "shown" : "hidden");
      btn.setAttribute("aria-pressed", shown ? "true" : "false");
    }
    apply(root.getAttribute("data-evidence") === "shown");
    btn.addEventListener("click", function () {
      var shown = root.getAttribute("data-evidence") !== "shown";
      apply(shown);
      try {
        window.localStorage.setItem(EVIDENCE_KEY, shown ? "shown" : "hidden");
      } catch (err) {
        // 保存できなくても、このページの中では切り替える
      }
    });
    window.addEventListener("storage", function (e) {
      if (e.key === EVIDENCE_KEY) { apply(e.newValue === "shown"); }
    });
  }

  function start() {
    setupNav();
    setupEvidenceToggle();
    if (!window.mermaid) { return; }
    // 既定の上限（記述 50000 文字、辺 500 本）では大きなシーケンス図が「上限を超えた」の図に置き換わるので広げる
    window.mermaid.initialize({ startOnLoad: false, securityLevel: "strict", maxTextSize: 1000000, maxEdges: 10000 });
    var figs = document.querySelectorAll("figure.diagram");
    // 描画は一つずつ順に行う（Mermaid の描画は同時に走らせない）
    var chain = Promise.resolve();
    Array.prototype.forEach.call(figs, function (fig) {
      chain = chain.then(function () { return setupDiagram(fig); });
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
