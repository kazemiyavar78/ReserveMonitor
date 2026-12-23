(function () {
  "use strict";
  var stage = document.getElementById("stage");
  var slides = Array.prototype.slice.call(document.querySelectorAll(".slide"));
  var messages = document.querySelectorAll("#ticker span");
  var seconds = Number(stage.dataset.seconds) || 20;
  var form = document.getElementById("settings");
  var loadedAt = Date.now();
  var current = 0;
  var segments = document.querySelectorAll(".seg[data-key]");
  var deadline = 0;

  function fa(value) {
    return String(value).replace(/[0-9]/g, function (d) { return "۰۱۲۳۴۵۶۷۸۹"[d]; });
  }

  // صحنه ۱۹۲۰×۱۰۸۰ به اندازه هر تلویزیون بزرگ یا کوچک می‌شود.
  function scale() {
    stage.style.transform = "scale(" + Math.min(window.innerWidth / 1920, window.innerHeight / 1080) + ")";
  }

  function clock() {
    var now = new Date();
    document.getElementById("clock").textContent = fa(("0" + now.getHours()).slice(-2) + ":" + ("0" + now.getMinutes()).slice(-2));
  }

  function show(index) {
    current = index;
    slides.forEach(function (s, i) { s.classList.toggle("on", i === index); });
    var s = slides[index];
    document.getElementById("heading").textContent = s.dataset.heading;
    var parts = Number(s.dataset.parts || 1);
    var text = slides.length > 1 ? "صفحه " + fa(index + 1) + " از " + fa(slides.length) : "";
    if (parts > 1) text += " · بخش " + fa(s.dataset.part) + " از " + fa(parts);
    document.getElementById("position").textContent = text;
    var following = slides[(index + 1) % slides.length];
    var key = s.dataset.key;
    // «بعدی» در نوار هفته اولین شیفتی است که با شیفت فعلی فرق دارد.
    var nextKey = "";
    for (var i = 1; i < slides.length && !nextKey; i++) {
      var candidate = slides[(index + i) % slides.length].dataset.key;
      if (candidate && candidate !== key) nextKey = candidate;
    }
    segments.forEach(function (seg) {
      seg.classList.toggle("now", !!key && seg.dataset.key === key);
      seg.classList.toggle("next", !!nextKey && seg.dataset.key === nextKey);
      seg.parentNode.parentNode.classList.toggle("current", !!seg.parentNode.querySelector(".now"));
    });
    deadline = Date.now() + seconds * 1000;
    nextLabel = following === s ? "" : key && following.dataset.key === key ? "ادامه همین شیفت" : following.dataset.label;
    countdown();
    var bar = document.getElementById("progress");
    bar.style.transition = "none";
    bar.style.width = "0";
    if (slides.length > 1) {
      void bar.offsetWidth;
      bar.style.transition = "width " + seconds + "s linear";
      bar.style.width = "100%";
    }
  }

  var nextLabel = "";
  function countdown() {
    var left = Math.max(1, Math.ceil((deadline - Date.now()) / 1000));
    document.getElementById("upcoming").textContent = nextLabel ? "بعدی: " + nextLabel + " (" + fa(left) + " ثانیه)" : "";
  }

  // داده تازه در پایان هر دور گرفته می‌شود و فقط وقتی سرور جواب بدهد.
  function reloadIfReachable() {
    if (!form.hidden) return;
    fetch(location.href, { cache: "no-store" }).then(function (r) {
      if (r.ok) location.reload();
    }).catch(function () {});
  }

  function next() {
    var index = (current + 1) % slides.length;
    if (index === 0 && Date.now() - loadedAt >= 60000) reloadIfReachable();
    if (slides.length > 1) show(index);
  }

  var tick = 0;
  function nextMessage() {
    if (!messages.length) return;
    messages.forEach(function (m, i) { m.classList.toggle("on", i === tick % messages.length); });
    tick++;
  }

  // تنظیمات
  var settings = JSON.parse(stage.dataset.settings);
  var checks = ["today_columns_only", "hide_finished_reserves", "show_schedule_image"];

  function fill() {
    form.display_mode.value = settings.display_mode;
    form.rotate_seconds.value = settings.rotate_seconds || seconds;
    checks.forEach(function (name) { form.elements[name].checked = settings[name]; });
    form.show_status.checked = !settings.hide_reserve_stats;
    form.querySelectorAll("[name=hidden_specialties]").forEach(function (box) {
      box.checked = settings.hidden_specialties.indexOf(box.value) >= 0;
    });
    form.website_address.value = settings.website_address;
    form.ticker_messages.value = settings.ticker_messages.join("\n");
  }

  function send(url, options) {
    var message = document.getElementById("message");
    fetch(url, options).then(function (r) {
      if (r.ok) location.reload();
      else message.textContent = "انجام نشد.";
    }).catch(function () { message.textContent = "ارتباط با سرور برقرار نشد."; });
  }

  document.getElementById("open-settings").onclick = function () { fill(); form.hidden = false; };
  document.getElementById("close-settings").onclick = function () { form.hidden = true; };
  form.onsubmit = function (event) {
    event.preventDefault();
    var body = Object.assign({}, settings);
    body.display_mode = form.display_mode.value;
    body.rotate_seconds = Number(form.rotate_seconds.value) || 0;
    checks.forEach(function (name) { body[name] = form.elements[name].checked; });
    body.hide_reserve_stats = !form.show_status.checked;
    body.hidden_specialties = Array.prototype.map.call(
      form.querySelectorAll("[name=hidden_specialties]:checked"), function (box) { return box.value; });
    body.website_address = form.website_address.value;
    body.ticker_messages = form.ticker_messages.value.split("\n");
    send("/api/display-settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  };
  var file = document.getElementById("image-file");
  if (file) file.onchange = function () {
    var data = new FormData();
    data.append("image", file.files[0]);
    send("/api/schedule-image", { method: "POST", headers: { "X-Requested-With": "fetch" }, body: data });
  };
  var remove = document.getElementById("delete-image");
  if (remove) remove.onclick = function () {
    if (confirm("تصویر حذف شود؟")) send("/api/schedule-image", { method: "DELETE", headers: { "X-Requested-With": "fetch" } });
  };

  var idle;
  document.addEventListener("mousemove", function () {
    document.body.classList.add("pointer");
    clearTimeout(idle);
    idle = setTimeout(function () { document.body.classList.remove("pointer"); }, 4000);
  });

  window.addEventListener("resize", scale);
  scale();
  clock();
  setInterval(clock, 5000);
  nextMessage();
  setInterval(nextMessage, (Number(stage.dataset.tickerSeconds) || 6) * 1000);
  show(0);
  setInterval(next, seconds * 1000);
  setInterval(countdown, 500);
})();
