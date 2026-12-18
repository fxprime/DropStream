const $ = (id) => document.getElementById(id);
let items = [],
  session = null,
  mode = "browser",
  statusKey = "";
function say(key) {
  statusKey = key;
  $("status").textContent = tr(key);
}
const ws = new WebSocket(
  "ws://" + location.host + location.pathname + "control",
);
function sync() {
  if (ws.readyState !== 1) return say("lost");
  const IP = $("network").value;
  if (!IP && items.length) return say("error");
  ws.send(
    JSON.stringify({
      IP,
      PIN: $("pin").checked,
      Files: items.map(({ id, file }) => ({
        ID: id,
        Name: file.name,
        Size: file.size,
      })),
    }),
  );
  render();
}
function render() {
  $("count").textContent = items.length;
  document.body.classList.toggle("loaded", items.length > 0);
  $("list").replaceChildren();
  items.forEach(({ file }, i) => {
    const li = document.createElement("li"),
      d = document.createElement("div"),
      sz = document.createElement("small");
    d.dir = "auto";
    d.textContent = file.name;
    sz.textContent =
      (file.size / 1048576).toLocaleString(document.documentElement.lang, {
        minimumFractionDigits: 1,
        maximumFractionDigits: 1,
      }) + " MB";
    d.append(sz);
    li.append(d);
    for (const [k, sign, offset] of [
      ["up", "↑", -1],
      ["down", "↓", 1],
      ["remove", "×", 0],
    ]) {
      const btn = document.createElement("button");
      btn.textContent = sign;
      btn.title = tr(k);
      btn.setAttribute("aria-label", tr(k) + " " + file.name);
      btn.disabled = !items[i + offset];
      btn.onclick = () => {
        const [item] = items.splice(i, 1);
        if (offset) items.splice(i + offset, 0, item);
        sync();
      };
      li.append(btn);
    }
    $("list").append(li);
  });
  $("active").hidden = !session;
  $("idle").hidden = !!session;
  $("network").disabled = $("pin").disabled = $("refresh").disabled = !!session;
  $("credentials").hidden = !session?.pin;
  $("credentials").replaceChildren();
  if (session?.pin) {
    const value = document.createElement("bdi");
    value.dir = "ltr";
    value.textContent = "drop · PIN " + session.pin;
    $("credentials").append(tr("user") + " ", value);
  }
  $("smartOptions").hidden = mode !== "smart";
  $("guide").hidden = mode === "smart" && !!session;
  if (session) {
    const qrMode = mode === "smart" && $("plain").checked ? "smartHTTP" : mode;
    $("qr").src = "data:image/png;base64," + session[qrMode];
    $("url").value =
      mode === "browser"
        ? session.page
        : mode === "smart"
          ? session.smartURL
          : session.url;
  } else {
    $("qr").removeAttribute("src");
    $("url").value = "";
  }
}
setupLanguage(() => {
  document.title = "DropStream · " + tr("badge");
  document
    .querySelectorAll("[data-t]")
    .forEach((e) => (e.textContent = tr(e.dataset.t)));
  $("url").setAttribute("aria-label", tr("url"));
  const empty = $("network").querySelector('option[value=""]');
  if (empty) empty.textContent = tr("none");
  if (statusKey) say(statusKey);
  render();
});
ws.onmessage = async (e) => {
  const m = JSON.parse(e.data);
  if (m.read) {
    const file = items.find((x) => x.id === m.id)?.file;
    const prefix = new ArrayBuffer(4);
    new DataView(prefix).setUint32(0, m.read);
    let data;
    try {
      data = await file.slice(m.offset, m.offset + m.length).arrayBuffer();
    } catch {
      say("unreadable");
      data = new ArrayBuffer(0);
    }
    if (ws.readyState === 1) ws.send(new Blob([prefix, data]));
    return;
  }
  if (m.networks) {
    const n = $("network"),
      prev = n.value;
    n.replaceChildren();
    for (const [ip, name] of Object.entries(m.networks))
      n.add(new Option(name + " · " + ip, ip));
    if (!n.length) n.add(new Option(tr("none"), ""));
    if (m.networks[prev]) n.value = prev;
  }
  if (m.error) {
    say("error");
    return;
  }
  if (m.stop) {
    session = null;
    say("stopped");
    if (items.length) sync();
  }
  if (m.url) {
    session = m;
    say("live");
  }
  if (m.updated) say("updated");
  render();
};
ws.onclose = () => {
  session = null;
  render();
  say("lost");
};
function add(files) {
  let skipped = false;
  for (const file of Array.from(files).sort((a, b) =>
    a.name.localeCompare(b.name, undefined, { numeric: true }),
  )) {
    if (
      !file.size ||
      !$("files")
        .accept.split(",")
        .includes("." + file.name.split(".").pop().toLowerCase()) ||
      items.some(
        (x) =>
          x.file.name === file.name &&
          x.file.size === file.size &&
          x.file.lastModified === file.lastModified,
      )
    ) {
      skipped = true;
      continue;
    }
    items.push({ id: crypto.randomUUID().replaceAll("-", ""), file });
  }
  if (items.length) sync();
  if (skipped) say("invalid");
}
$("add").onclick = $("drop").onclick = () => $("files").click();
$("files").onchange = (e) => {
  add(e.target.files);
  e.target.value = "";
};
window.ondragover = (e) => {
  e.preventDefault();
  document.body.classList.add("drag");
};
window.ondragleave = () => document.body.classList.remove("drag");
window.ondrop = (e) => {
  e.preventDefault();
  document.body.classList.remove("drag");
  add(e.dataTransfer.files);
};
$("refresh").onclick = () => ws.send("{}");
$("stop").onclick = () => {
  items = [];
  sync();
};
for (const input of document.querySelectorAll('input[name="mode"]'))
  input.onchange = () => {
    if (input.checked) {
      mode = input.id;
      render();
    }
  };
$("plain").onchange = render;
$("copy").onclick = async () => {
  try {
    await navigator.clipboard.writeText($("url").value);
    say("copied");
  } catch {
    $("url").select();
  }
};
