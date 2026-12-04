/* Go 并发 7 大模式 · 架构师训练营 — 共享脚本
 * 1. 左侧导航（由 PAGES 生成）+ 本页目录
 * 2. <script type="text/x-go"> 代码块渲染（高亮、复制、填空 ⟦答案‖备选⟧）
 * 3. 填空题：检查 / 显示答案 / 重置
 * 4. 本章掌握标记（localStorage）
 */
(function () {
  'use strict';

  var PAGES = [
    { f: 'index.html', no: '00', t: '总览 · 学习方法', g: '起步' },
    { f: '01-worker-pool.html', no: '01', t: 'Worker Pool 工作池', g: '七大模式' },
    { f: '02-pipeline.html', no: '02', t: 'Pipeline 流水线', g: '七大模式' },
    { f: '03-fanout-fanin.html', no: '03', t: 'Fan-out / Fan-in 扇出扇入', g: '七大模式' },
    { f: '04-first-ordone.html', no: '04', t: 'First / Or-Done 竞速', g: '七大模式' },
    { f: '05-errgroup.html', no: '05', t: 'Errgroup 错误组', g: '七大模式' },
    { f: '06-singleflight.html', no: '06', t: 'Singleflight 合并请求', g: '七大模式' },
    { f: '07-token-bucket.html', no: '07', t: 'Token Bucket 令牌桶', g: '七大模式' },
    { f: '08-composition.html', no: '08', t: '组合实战 · 生产案例', g: '综合' },
    { f: '09-advanced.html', no: '09', t: 'atomic · race · 测试 · pprof · 反射', g: '进阶' }
  ];
  var LS = 'gocp.done.';

  var here = location.pathname.split('/').pop() || 'index.html';
  try { here = decodeURIComponent(here); } catch (e) {}
  var curIdx = PAGES.findIndex(function (p) { return p.f === here; });
  if (curIdx < 0) curIdx = 0;

  function esc(s) { return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;'); }
  function el(tag, cls, html) { var e = document.createElement(tag); if (cls) e.className = cls; if (html != null) e.innerHTML = html; return e; }

  /* ---------------- 1. 导航 ---------------- */
  function buildRail() {
    var rail = el('nav', 'rail');
    var html = '<div class="rail__brand"><div class="mark">GO · CONCURRENCY</div><div class="t">并发 7 大模式 · 架构师训练营</div></div><div class="rail__scroll">';
    var lastG = '';
    PAGES.forEach(function (p, i) {
      if (p.g !== lastG) { html += '<div class="rail__group">' + p.g + '</div>'; lastG = p.g; }
      var done = localStorage.getItem(LS + p.f) === '1';
      html += '<a class="pg' + (i === curIdx ? ' cur' : '') + '" href="' + p.f + '"><span class="no">' + p.no + '</span><span>' + p.t + '</span>' + (done ? '<span class="ok">✔</span>' : '') + '</a>';
      if (i === curIdx) {
        var hs = document.querySelectorAll('main h2[id]');
        if (hs.length) {
          html += '<div class="toc">';
          hs.forEach(function (h) {
            var txt = h.cloneNode(true); var sn = txt.querySelector('.sn'); if (sn) sn.remove();
            html += '<a href="#' + h.id + '">' + esc(txt.textContent.trim()) + '</a>';
          });
          html += '</div>';
        }
      }
    });
    html += '</div><div class="rail__foot">进度保存在本浏览器 · 填空支持 Enter 检查</div>';
    rail.innerHTML = html;
    document.body.prepend(rail);
    var btn = el('button', 'menu-btn', '☰ 目录');
    btn.onclick = function () { document.body.classList.toggle('rail-open'); };
    document.body.prepend(btn);
    var bar = el('div'); bar.id = 'progress'; document.body.prepend(bar);

    var tocLinks = Array.prototype.slice.call(rail.querySelectorAll('.toc a'));
    function onScroll() {
      var h = document.documentElement, max = h.scrollHeight - h.clientHeight;
      bar.style.transform = 'scaleX(' + (max > 0 ? h.scrollTop / max : 0) + ')';
      var cur = null;
      tocLinks.forEach(function (a) {
        var t = document.getElementById(a.getAttribute('href').slice(1));
        if (t && t.getBoundingClientRect().top < 120) cur = a;
      });
      tocLinks.forEach(function (a) { a.classList.toggle('on', a === cur); });
    }
    addEventListener('scroll', onScroll, { passive: true });
    onScroll();
  }

  /* ---------------- 2. 代码高亮 ---------------- */
  var KW = new Set('break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var'.split(' '));
  var TY = new Set('bool byte complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr any comparable true false nil iota'.split(' '));
  var BI = new Set('append cap clear close complex copy delete imag len make max min new panic print println real recover'.split(' '));
  var GO_RE = /(\/\/[^\n]*|\/\*[\s\S]*?\*\/)|("(?:\\.|[^"\\\n])*"|`[^`]*`|'(?:\\.|[^'\\\n])*')|(\b0x[0-9a-fA-F_]+\b|\b\d[\d_]*(?:\.\d+)?(?:e[+-]?\d+)?\b)|([A-Za-z_]\w*)/g;

  function hlGo(src) {
    var out = '', last = 0, m;
    GO_RE.lastIndex = 0;
    while ((m = GO_RE.exec(src))) {
      out += esc(src.slice(last, m.index));
      var s = m[0];
      if (m[1]) {
        var cls = 'c';
        if (/💡|提示|TIP/.test(s)) cls = 'c tip';
        else if (/⚠|易错|坑|BUG|❌/.test(s)) cls = 'c warn';
        out += '<span class="' + cls + '">' + esc(s) + '</span>';
      } else if (m[2]) out += '<span class="s">' + esc(s) + '</span>';
      else if (m[3]) out += '<span class="n">' + s + '</span>';
      else {
        var nxt = src.charAt(GO_RE.lastIndex);
        if (KW.has(s)) out += '<span class="k">' + s + '</span>';
        else if (TY.has(s)) out += '<span class="t">' + s + '</span>';
        else if (BI.has(s) && nxt === '(') out += '<span class="f">' + s + '</span>';
        else if (nxt === '(') out += '<span class="f">' + s + '</span>';
        else out += s;
      }
      last = GO_RE.lastIndex;
    }
    return out + esc(src.slice(last));
  }
  function hlShell(src) {
    return src.split('\n').map(function (l) {
      if (/^\s*#/.test(l)) return '<span class="c">' + esc(l) + '</span>';
      if (/^\s*\$ /.test(l)) return '<span class="k">$</span> ' + esc(l.replace(/^\s*\$ /, ''));
      return esc(l);
    }).join('\n');
  }
  function dedent(s) {
    s = s.replace(/^\s*\n/, '').replace(/\s+$/, '');
    var lines = s.split('\n'), min = Infinity;
    lines.forEach(function (l) { if (l.trim()) { var n = l.match(/^[ \t]*/)[0].length; if (n < min) min = n; } });
    if (min === Infinity) min = 0;
    return lines.map(function (l) { return l.slice(min); }).join('\n');
  }

  var BLANK_RE = /⟦([\s\S]*?)⟧/g;
  var circled = Array.from('①②③④⑤⑥⑦⑧⑨⑩⑪⑫⑬⑭⑮⑯⑰⑱⑲⑳㉑㉒㉓㉔㉕㉖㉗㉘㉙㉚㉛㉜㉝㉞㉟');

  function renderCode(sc) {
    var raw = dedent(sc.textContent);
    var lang = sc.getAttribute('data-lang') || 'go';
    var quiz = sc.closest('.quiz');
    var base = quiz ? (+quiz.getAttribute('data-nblank') || 0) : 0;
    var blanks = [];
    var src = raw.replace(BLANK_RE, function (_, a) { blanks.push(a.split('‖')); return String.fromCharCode(0xE100 + blanks.length - 1); });
    if (quiz) quiz.setAttribute('data-nblank', base + blanks.length);
    var html = lang === 'go' ? hlGo(src) : (lang === 'bash' ? hlShell(src) : esc(src));
    html = html.replace(/[\uE100-\uE1FF]/g, function (ch) {
      var i = ch.charCodeAt(0) - 0xE100;
      var alts = blanks[i];
      var w = Math.max(4, Math.min(48, Math.max.apply(null, alts.map(function (a) { return a.length; })) + 2));
      var ph = circled[base + i] || '(' + (base + i + 1) + ')';
      return '<span class="blank"><input spellcheck="false" autocomplete="off" style="width:' + w + 'ch" placeholder="' + ph + '" data-a="' + esc(alts.join('‖')).replace(/"/g, '&quot;') + '"></span>';
    });
    var kind = sc.getAttribute('data-kind') || '';
    var wrap = el('div', 'codewrap' + (kind ? ' ' + kind : ''));
    var title = sc.getAttribute('data-title') || (lang === 'go' ? 'go' : lang);
    if (kind === 'bad') title = '❌ ' + title; else if (kind === 'good') title = '✅ ' + title;
    var bar = el('div', 'codebar', '<span class="ttl">' + esc(title) + '</span><span class="sp"></span>');
    var copy = el('button', null, blanks.length ? '复制（含答案）' : '复制');
    copy.type = 'button';
    copy.onclick = function () {
      var text = raw.replace(BLANK_RE, function (_, a) { return a.split('‖')[0]; });
      var done = function () { copy.textContent = '已复制'; setTimeout(function () { copy.textContent = blanks.length ? '复制（含答案）' : '复制'; }, 1400); };
      if (navigator.clipboard && navigator.clipboard.writeText) navigator.clipboard.writeText(text).then(done, fb); else fb();
      function fb() { var ta = el('textarea'); ta.value = text; ta.style.position = 'fixed'; ta.style.opacity = '0'; document.body.appendChild(ta); ta.select(); try { document.execCommand('copy'); done(); } catch (e) {} ta.remove(); }
    };
    bar.appendChild(copy);
    var pre = el('pre');
    pre.innerHTML = html;
    wrap.appendChild(bar); wrap.appendChild(pre);
    sc.parentNode.replaceChild(wrap, sc);
  }

  /* ---------------- 3. 填空题 ---------------- */
  function norm(s) { return s.replace(/\s+/g, '').replace(/;$/, ''); }
  function isRight(inp) {
    var v = norm(inp.value);
    return inp.getAttribute('data-a').split('‖').some(function (a) { return norm(a) === v; });
  }
  function setupQuiz(q) {
    var inputs = Array.prototype.slice.call(q.querySelectorAll('.blank input'));
    if (!inputs.length) return;
    var bar = el('div', 'qbar');
    var bCheck = el('button', 'pri', '检查答案'), bShow = el('button', null, '显示答案'), bReset = el('button', null, '重置');
    var score = el('span', 'score', '共 ' + inputs.length + ' 空');
    [bCheck, bShow, bReset].forEach(function (b) { b.type = 'button'; bar.appendChild(b); });
    bar.appendChild(score);
    var anchor = q.querySelector('details');
    if (anchor) q.insertBefore(bar, anchor); else q.appendChild(bar);

    function check() {
      var ok = 0;
      inputs.forEach(function (i) {
        i.classList.remove('shown');
        var r = isRight(i);
        i.classList.toggle('ok', r); i.classList.toggle('bad', !r);
        if (r) ok++;
      });
      score.textContent = '得分 ' + ok + ' / ' + inputs.length + (ok === inputs.length ? ' · 全对！' : '');
      score.classList.toggle('full', ok === inputs.length);
    }
    bCheck.onclick = check;
    bShow.onclick = function () {
      inputs.forEach(function (i) { i.value = i.getAttribute('data-a').split('‖')[0]; i.classList.remove('ok', 'bad'); i.classList.add('shown'); });
      score.textContent = '已显示答案（建议重置后再默写一遍）'; score.classList.remove('full');
      var d = q.querySelector('details'); if (d) d.open = true;
    };
    bReset.onclick = function () {
      inputs.forEach(function (i) { i.value = ''; i.classList.remove('ok', 'bad', 'shown'); });
      score.textContent = '共 ' + inputs.length + ' 空'; score.classList.remove('full');
    };
    inputs.forEach(function (i, k) {
      i.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') { e.preventDefault(); check(); var n = inputs[k + 1]; if (n) n.focus(); }
      });
      i.addEventListener('input', function () { i.classList.remove('ok', 'bad', 'shown'); });
    });
  }

  /* ---------------- 4. 完成标记 + 翻页 ---------------- */
  function buildFooter() {
    var main = document.querySelector('main');
    if (!main) return;
    var p = PAGES[curIdx];
    var box = el('div', 'done-box', '<div><b>本章自检：</b>能不看答案独立写出本页所有填空题，并能讲清每个"易错点"的根因，才算掌握。</div>');
    var b = el('button');
    function paint() { var d = localStorage.getItem(LS + p.f) === '1'; b.textContent = d ? '✔ 已掌握（点击取消）' : '标记本章已掌握'; b.classList.toggle('on', d); }
    b.onclick = function () { var d = localStorage.getItem(LS + p.f) === '1'; localStorage.setItem(LS + p.f, d ? '0' : '1'); paint(); var a = document.querySelector('.rail a.pg.cur'); if (a) { var ok = a.querySelector('.ok'); if (!d && !ok) a.insertAdjacentHTML('beforeend', '<span class="ok">✔</span>'); if (d && ok) ok.remove(); } };
    paint(); box.appendChild(b); main.appendChild(box);
    var pg = el('div', 'pager');
    var prev = PAGES[curIdx - 1], next = PAGES[curIdx + 1];
    pg.innerHTML = (prev ? '<a href="' + prev.f + '">← ' + prev.no + ' ' + prev.t + '</a>' : '<span></span>') +
      (next ? '<a class="nx" href="' + next.f + '">' + next.no + ' ' + next.t + ' →</a>' : '<span></span>');
    main.appendChild(pg);
  }

  document.addEventListener('DOMContentLoaded', function () {
    document.querySelectorAll('script[type="text/x-go"]').forEach(renderCode);
    document.querySelectorAll('.quiz').forEach(setupQuiz);
    buildRail();
    buildFooter();
  });
})();
