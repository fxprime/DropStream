const $ = (id) => document.getElementById(id),
  movie = $("movie");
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
      btn.onclick = () => select(j, true);
      li.append(btn);
      return li;
    }),
  );
  message(notice);
}
function select(i, play) {
  if (!tracks[i]) return;
  const target = tracks[i].Path;
  if (target !== path || movie.error) {
    path = target;
    movie.src = path;
    message("");
    render();
  }
  if (play)
    movie.play().catch((err) => {
      if (path === target && err.name !== "AbortError")
        message(err.name === "NotAllowedError" ? "tap" : "error");
    });
}
function receive(next) {
  connected = true;
  status();
  if (notice === "offline") message(movie.error ? "error" : "");
  const old = index(),
    playing = !movie.paused && !movie.ended;
  if (JSON.stringify(next) === JSON.stringify(tracks)) return;
  tracks = next;
  if (index() < 0)
    select(Math.min(Math.max(old, 0), tracks.length - 1), playing);
  else {
    render();
    if (movie.ended) select(index() + 1, true);
  }
}
$("next").onclick = () => select(index() + 1, true);
$("prev").onclick = () => select(index() - 1, true);
movie.onended = () => select(index() + 1, true);
movie.onerror = () => message("error");
movie.onplaying = () => message("");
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
setupLanguage(render);
connect();
