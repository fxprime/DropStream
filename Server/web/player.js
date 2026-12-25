const $ = (id) => document.getElementById(id),
  movie = $("movie");
const photo = $("photo"),
  slides = $("slides");
let slideTimer,
  running = false,
  ready = false,
  finished = false;
const isPhoto = (url) => /\.(jpe?g|png|webp|gif|avif)$/i.test(url);
function slideControls() {
  $("playSlides").textContent = running
    ? "Ⅱ " + tr("pauseSlides")
    : "▶ " + tr("slides");
  $("delay").setAttribute("aria-label", tr("seconds"));
  $("expand").setAttribute("aria-label", tr("expand"));
}
function schedule() {
  clearTimeout(slideTimer);
  if (!running || !ready || !isPhoto(path)) return;
  slideTimer = setTimeout(
    () => {
      if (tracks[index() + 1]) select(index() + 1, true);
      else {
        running = false;
        finished = true;
        slideControls();
      }
    },
    Number($("delay").value) * 1000,
  );
}
function enlarge(on) {
  resetView();
  $("stage").classList.toggle("expanded", on);
  $("expandVideo").setAttribute("aria-pressed", String(on));
  $("expand").setAttribute("aria-pressed", String(on));
  document.body.classList.toggle("zoomed", on);
}
$("expand").onclick = () => enlarge(!$("stage").classList.contains("expanded"));
photo.onclick = () => {
  if (scale === 1) $("expand").click();
};
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") enlarge(false);
});
$("delay").onchange = schedule;
$("playSlides").onclick = () => {
  if (finished && tracks.length > 1) {
    select(0, true);
    return;
  }
  finished = false;
  running = !running;
  slideControls();
  schedule();
};
photo.onload = () => {
  ready = true;
  schedule();
};
photo.onerror = () => {
  if (isPhoto(path)) {
    running = false;
    ready = false;
    slideControls();
    message("imageError");
  }
};
let tracks = [],
  path = "",
  connected = false,
  notice = "",
  source,
  timer,
  epoch = 0;
function message(key) {
  notice = key;
  $("notice").textContent = key ? tr(key === "error" ? "media" : key) : "";
}
const index = () => tracks.findIndex((v) => v.Path === path);
function status() {
  $("live").textContent = connected ? "● " + tr("online") : tr("connecting");
  $("live").classList.toggle("off", !connected);
}
function render() {
  transport();
  slideControls();
  status();
  document.title = "DropStream · " + tr("player");
  $("prev").textContent = "‹ " + tr("prev");
  $("next").textContent = tr("next") + " ›";
  $("heading").textContent = tr("playlist");
  $("fallback").textContent = tr("fallback");
  $("count").textContent = tracks.length;
  const i = index();
  $("prev").disabled = i <= 0;
  $("next").disabled = i < 0 || i >= tracks.length - 1;
  $("title").textContent = tracks[i]?.Name || "DropStream";
  $("queue").replaceChildren(
    ...tracks.map((item, j) => {
      const li = document.createElement("li"),
        btn = document.createElement("button"),
        span = document.createElement("span");
      span.dir = "auto";
      span.textContent = item.Name;
      btn.append(span);
      btn.setAttribute("aria-current", String(j === i));
      btn.onclick = () => select(j, !isPhoto(item.Path) || running);
      li.append(btn);
      return li;
    }),
  );
  message(notice);
}
let converted = false,
  requested = false,
  offset = 0;
let firstFrameTimer,
  attempt = 0,
  retryAt = null,
  resumeOriginal = false;
const timeline = $("timeline");
let duration = 0,
  probing,
  dragging = false;
function timestamp(seconds) {
  const t = Math.floor(seconds);
  const pad = (n) => String(n).padStart(2, "0");
  return (
    (duration >= 3600 ? Math.floor(t / 3600) + ":" : "") +
    pad(Math.floor(t / 60) % 60) +
    ":" +
    pad(t % 60)
  );
}
function updateTime() {
  if (!converted || !duration) return;
  if (!dragging)
    timeline.value = Math.min(duration, offset + movie.currentTime);
  const value = timestamp(timeline.valueAsNumber) + " / " + timestamp(duration);
  $("clock").textContent = value;
  timeline.setAttribute("aria-valuetext", value);
}
function transport() {
  const custom = converted && duration > 0;
  movie.controls = !custom;
  $("seekBar").hidden = !custom;
  if (!custom) return;
  timeline.max = duration;
  timeline.setAttribute("aria-label", tr("seek"));
  $("togglePlay").textContent = movie.paused ? "▶" : "Ⅱ";
  $("togglePlay").setAttribute(
    "aria-label",
    tr(movie.paused ? "play" : "pauseSlides"),
  );
  $("mute").textContent = movie.muted ? "🔇" : "🔊";
  $("mute").setAttribute("aria-label", tr("mute"));
  $("mute").setAttribute("aria-pressed", String(movie.muted));
  $("expandVideo").setAttribute("aria-label", tr("expand"));
  updateTime();
}
async function readDuration() {
  if (duration || probing) return;
  const task = new AbortController();
  probing = task;
  try {
    const response = await fetch(path + "?browser=duration", {
      signal: task.signal,
    });
    if (!response.ok) return;
    const total = Number(await response.text());
    if (task === probing && Number.isFinite(total) && total > 0) {
      duration = total;
      transport();
    }
  } catch {
  } finally {
    if (task === probing) probing = null;
  }
}
$("togglePlay").onclick = () => (movie.paused ? playCurrent() : movie.pause());
$("mute").onclick = () => (movie.muted = !movie.muted);
$("expandVideo").onclick = () => $("expand").click();
movie.onvolumechange = transport;
movie.ontimeupdate = updateTime;
timeline.oninput = () => {
  dragging = true;
  updateTime();
};
timeline.onpointercancel = () => {
  dragging = false;
  updateTime();
};
timeline.onchange = () => {
  dragging = false;
  if (!converted || !duration) return;
  const goal = Math.min(timeline.valueAsNumber, Math.max(0, duration - 0.25));
  // Chrome can reload a non-range fMP4 from its old start even when
  // buffered includes the target. Commit once, on release, at the new time.
  startConversion(goal, true);
};
function cancelCheck() {
  clearTimeout(firstFrameTimer);
  attempt++;
}
function noPicture() {
  const frames = movie.getVideoPlaybackQuality?.().totalVideoFrames;
  return (
    movie.readyState < 2 ||
    (movie.currentTime < 0.05 && !frames) ||
    (frames === 0 && movie.videoWidth === 0)
  );
}
function watchStart() {
  cancelCheck();
  if (
    converted ||
    !path ||
    movie.hidden ||
    (retryAt === null && movie.currentTime > 0.05)
  )
    return;
  const id = attempt;
  const stalled = () =>
    id === attempt &&
    requested &&
    !movie.paused &&
    !movie.ended &&
    (!movie.seeking || retryAt !== null) &&
    !converted &&
    connected &&
    !document.hidden &&
    (noPicture() || (retryAt !== null && movie.currentTime <= retryAt + 0.05));
  firstFrameTimer = setTimeout(async () => {
    if (!stalled()) return;
    // Confirm the sender can actually deliver bytes before escalating.
    const ac = new AbortController(),
      limit = setTimeout(() => ac.abort(), 4000);
    try {
      const response = await fetch(path + "?check=1", {
        headers: { Range: "bytes=0-1023" },
        signal: ac.signal,
        cache: "no-store",
      });
      if (
        response.status === 206 &&
        (await response.arrayBuffer()).byteLength &&
        stalled()
      )
        compatibleSource();
    } catch {
    } finally {
      clearTimeout(limit);
    }
  }, 6000);
}
function retryOriginal() {
  cancelCheck();
  resumeOriginal = false;
  retryAt = offset + movie.currentTime;
  converted = false;
  if ($("stage").classList.contains("expanded")) enlarge(false);
  movie.src = path;
  transport();
  message("");
  playCurrent();
}
function compatibleSource() {
  if (converted || !path || isPhoto(path) || movie.hidden) return;
  cancelCheck();
  const resume = requested || !movie.paused;
  startConversion(
    retryAt ?? (Number.isFinite(movie.currentTime) ? movie.currentTime : 0),
    resume,
  );
}
function startConversion(goal, resume) {
  offset = goal;
  dragging = false;
  readDuration();
  retryAt = null;
  resumeOriginal = false;
  converted = true;
  movie.src = path + "?browser=h264&start=" + offset.toFixed(3);
  transport();
  message("converting");
  if (resume) playCurrent();
}
function playCurrent() {
  const expected = movie.src;
  requested = true;
  movie.play().catch((err) => {
    if (movie.src !== expected || err.name === "AbortError") return;
    if (err.name === "NotAllowedError") {
      requested = false;
      message("tap");
      return;
    }
    if (
      err.name === "NotSupportedError" &&
      !converted &&
      (!movie.error || movie.error.code >= 3)
    )
      compatibleSource();
    else message(converted ? "convertError" : "error");
  });
}
function select(i, play) {
  if (!tracks[i]) return;
  const target = tracks[i].Path;
  clearTimeout(slideTimer);
  finished = false;
  const image = isPhoto(target);
  running = image && play;
  if (target !== path || movie.error || (image && !ready)) {
    resetView();
    cancelCheck();
    retryAt = null;
    resumeOriginal = false;
    probing?.abort();
    probing = null;
    duration = 0;
    dragging = false;
    path = target;
    converted = false;
    requested = false;
    offset = 0;
    movie.hidden = image;
    photo.hidden = slides.hidden = !image;
    ready = false;
    if (image) {
      movie.pause();
      if (movie.hasAttribute("src")) {
        movie.removeAttribute("src");
        movie.load();
      }
      photo.alt = tracks[i].Name;
      photo.src = target;
    } else {
      enlarge(false);
      photo.removeAttribute("src");
      movie.src = target;
    }
    message("");
    render();
  }
  if (image) {
    slideControls();
    schedule();
    return;
  }
  if (play) playCurrent();
}
function receive(next) {
  connected = true;
  status();
  if (notice === "offline") message(movie.error ? "error" : "");
  const old = index(),
    playing = isPhoto(path) ? running : !movie.paused && !movie.ended;
  if (JSON.stringify(next) === JSON.stringify(tracks)) return;
  tracks = next;
  if (index() < 0)
    select(Math.min(Math.max(old, 0), tracks.length - 1), playing);
  else {
    render();
    if (finished || (!isPhoto(path) && movie.ended)) select(index() + 1, true);
  }
}
$("next").onclick = () =>
  select(index() + 1, running || !isPhoto(tracks[index() + 1]?.Path));
$("prev").onclick = () =>
  select(index() - 1, running || !isPhoto(tracks[index() - 1]?.Path));
movie.onended = () => select(index() + 1, true);
movie.onplay = () => {
  transport();
  requested = true;
  if (converted && resumeOriginal) {
    retryOriginal();
    return;
  }
  watchStart();
};
movie.onpause = () => {
  if (!movie.paused) return;
  transport();
  resumeOriginal =
    converted &&
    !movie.ended &&
    !movie.error &&
    !movie.seeking &&
    !document.hidden &&
    movie.readyState >= 2;
  if (!movie.error) {
    requested = false;
    cancelCheck();
  }
};
movie.onloadedmetadata = () => {
  if (movie.hidden || !path) return;
  if (!converted && retryAt !== null && movie.videoWidth > 0) {
    movie.currentTime = retryAt;
    return;
  }
  // Some browsers accept the audio track but silently discard unsupported video.
  if (
    !converted &&
    movie.videoWidth === 0 &&
    movie.videoHeight === 0 &&
    movie.readyState >= 1
  ) {
    compatibleSource();
  }
};
movie.onerror = () => {
  if (!movie.error || isPhoto(path)) return;
  if (!converted && [3, 4].includes(movie.error.code)) {
    compatibleSource();
    return;
  }
  message(converted ? "convertError" : "error");
};
movie.onplaying = () => {
  if (
    !converted &&
    !movie.seeking &&
    retryAt !== null &&
    movie.currentTime >= retryAt - 0.1
  )
    retryAt = null;
  message(converted ? "converted" : "");
};
function offline() {
  connected = false;
  status();
  message("offline");
}
function connect() {
  const id = ++epoch;
  source?.close();
  clearTimeout(timer);
  if ("EventSource" in window) {
    source = new EventSource("events");
    source.onmessage = (e) => {
      if (id === epoch) receive(JSON.parse(e.data));
    };
    source.onerror = () => {
      if (id !== epoch) return;
      offline();
      if (source.readyState === EventSource.CLOSED)
        timer = setTimeout(connect, 3500);
    };
  } else {
    const poll = async () => {
      try {
        const response = await fetch("queue.json", { cache: "no-store" });
        if (!response.ok) throw Error();
        const data = await response.json();
        if (id === epoch) receive(data);
      } catch {
        if (id === epoch) offline();
      }
      if (id === epoch) timer = setTimeout(poll, 2500);
    };
    poll();
  }
}
document.addEventListener("visibilitychange", () => {
  if (!document.hidden) connect();
});
window.addEventListener("pagehide", () => {
  epoch++;
  source?.close();
  clearTimeout(timer);
});
window.addEventListener("pageshow", (e) => {
  if (e.persisted) connect();
});
// Handle gestures only inside the media frame. Leave the surrounding page
// and the bottom strip of native video controls to the browser.
const frame = $("viewport");
let scale = 1,
  tx = 0,
  ty = 0,
  gesture = null,
  lastTap = null,
  tapTimer,
  suppressClick = 0;
const clamp = (n, min, max) => Math.min(max, Math.max(min, n));
function resetView() {
  clearTimeout(tapTimer);
  lastTap = gesture = null;
  scale = 1;
  tx = ty = 0;
  frame.classList.remove("magnified");
  photo.style.transform = movie.style.transform = "";
}
function drawView() {
  const media = movie.hidden ? photo : movie;
  const w = frame.clientWidth,
    h = frame.clientHeight;
  const iw = media.naturalWidth || media.videoWidth || w;
  const ih = media.naturalHeight || media.videoHeight || h;
  const fit = Math.min(w / iw, h / ih) * scale;
  const mx = Math.max(0, (iw * fit - w) / 2),
    my = Math.max(0, (ih * fit - h) / 2);
  tx = clamp(tx, -mx, mx);
  ty = clamp(ty, -my, my);
  media.style.transform =
    scale === 1
      ? ""
      : "translate(" + tx + "px," + ty + "px) scale(" + scale + ")";
  frame.classList.toggle("magnified", scale > 1);
}
function pair(points) {
  const [a, b] = points,
    r = frame.getBoundingClientRect();
  return {
    x: (a.clientX + b.clientX - r.left - r.right) / 2,
    y: (a.clientY + b.clientY - r.top - r.bottom) / 2,
    d: Math.max(1, Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY)),
  };
}
function consume(e) {
  if (e.cancelable) e.preventDefault();
  suppressClick = performance.now() + 450;
}
frame.addEventListener(
  "click",
  (e) => {
    if (performance.now() < suppressClick) {
      e.preventDefault();
      e.stopPropagation();
    }
  },
  true,
);
frame.addEventListener(
  "touchstart",
  (e) => {
    const points = e.touches;
    if (points.length >= 2) {
      consume(e);
      clearTimeout(tapTimer);
      lastTap = null;
      gesture = { pinch: pair(points), scale, tx, ty };
      if (running) {
        running = false;
        clearTimeout(slideTimer);
        slideControls();
      }
      return;
    }
    const { clientX: x, clientY: y } = points[0];
    if (
      !movie.hidden &&
      scale === 1 &&
      frame.getBoundingClientRect().bottom - y < 56
    ) {
      gesture = null;
      return;
    }
    gesture = { x, y, tx, ty, time: performance.now() };
  },
  { passive: false },
);
frame.addEventListener(
  "touchmove",
  (e) => {
    const g = gesture;
    if (!g) return;
    if (g.pinch) {
      consume(e);
      if (e.touches.length !== 2) return;
      const p = pair(e.touches);
      scale = clamp((g.scale * p.d) / g.pinch.d, 1, 5);
      tx = p.x - ((g.pinch.x - g.tx) * scale) / g.scale;
      ty = p.y - ((g.pinch.y - g.ty) * scale) / g.scale;
      drawView();
      return;
    }
    const dx = e.touches[0].clientX - g.x,
      dy = e.touches[0].clientY - g.y;
    if (Math.hypot(dx, dy) > 9) {
      g.moved = true;
      clearTimeout(tapTimer);
      lastTap = null;
    }
    if (scale > 1) {
      consume(e);
      tx = g.tx + dx;
      ty = g.ty + dy;
      drawView();
    } else if (g.moved && Math.abs(dx) > Math.abs(dy)) consume(e);
  },
  { passive: false },
);
frame.addEventListener(
  "touchend",
  (e) => {
    const g = gesture;
    if (!g) return;
    if (g.pinch) {
      consume(e);
      if (!e.touches.length) {
        gesture = null;
        if (scale < 1.04) resetView();
      }
      return;
    }
    gesture = null;
    const { clientX: x, clientY: y } = e.changedTouches[0];
    const dx = x - g.x,
      dy = y - g.y,
      now = performance.now();
    if (
      scale === 1 &&
      Math.abs(dx) >= Math.max(42, frame.clientWidth * 0.1) &&
      Math.abs(dx) > 1.5 * Math.abs(dy) &&
      now - g.time < 900
    ) {
      consume(e);
      clearTimeout(tapTimer);
      lastTap = null;
      $(dx < 0 ? "next" : "prev").click();
      return;
    }
    if (g.moved || Math.hypot(dx, dy) > 10 || now - g.time > 350) return;
    if (
      lastTap &&
      now - lastTap.time < 330 &&
      Math.hypot(lastTap.x - x, lastTap.y - y) < 40
    ) {
      consume(e);
      resetView();
      return;
    }
    if (scale > 1 || movie.hidden) consume(e);
    lastTap = { x, y, time: now };
    if (movie.hidden && scale === 1) {
      clearTimeout(tapTimer);
      tapTimer = setTimeout(() => $("expand").click(), 340);
    }
  },
  { passive: false },
);
frame.addEventListener("touchcancel", () => {
  gesture = lastTap = null;
  clearTimeout(tapTimer);
});
window.addEventListener("resize", () => {
  if (scale > 1) drawView();
});

setupLanguage(render);
connect();
