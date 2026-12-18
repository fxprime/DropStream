const $ = (id) => document.getElementById(id);
const words = {
  playlist: ["Playlist", "เพลย์ลิสต์"],
  add: ["+ Add videos", "+ เพิ่มวิดีโอ"],
  drop: ["Drop videos here", "ลากวิดีโอมาวางที่นี่"],
  browse: ["or click to browse files", "หรือคลิกเพื่อเลือกไฟล์"],
  local: ["All local. No cloud uploads.", "ทำงานในเครื่อง ไม่อัปโหลดขึ้นคลาวด์"],
  keep: [
    "Keep this tab open and your computer awake. Anyone with access to the link can also view videos you add later.",
    "เปิดแท็บนี้ไว้และอย่าให้เครื่องพัก ผู้ที่เข้าถึงลิงก์ได้จะเห็นคลิปที่เพิ่มภายหลังด้วย",
  ],
  share: ["Watch on your phone", "ดูบนมือถือ"],
  network: ["Local network", "เครือข่ายในเครื่อง"],
  refresh: ["Refresh", "รีเฟรช"],
  pin: ["Require a PIN", "ใช้ PIN"],
  waiting: ["Add a video to create a QR code.", "เพิ่มวิดีโอเพื่อสร้าง QR Code"],
  browser: ["Browser", "เว็บ"],
  vlc: ["VLC", "VLC"],
  copy: ["Copy URL", "คัดลอกลิงก์"],
  stop: ["Stop sharing", "หยุดแชร์"],
  guide: [
    "Scan Browser for a live playlist. In VLC, reopen the M3U link to refresh. Use a trusted LAN. HTTP is unencrypted.",
    "สแกนแบบเว็บเพื่ออัปเดตคิวอัตโนมัติ ใน VLC ให้เปิดลิงก์ M3U ซ้ำ ใช้เครือข่ายที่ไว้ใจได้เพราะ HTTP ไม่เข้ารหัส",
  ],
  none: ["No local IPv4 address", "ไม่พบ IP ภายใน"],
  error: ["Check your network, then refresh.", "ตรวจสอบเครือข่ายแล้วรีเฟรช"],
  up: ["Move up", "เลื่อนขึ้น"],
  down: ["Move down", "เลื่อนลง"],
  remove: ["Remove", "เอาออก"],
  copied: ["Link copied", "คัดลอกแล้ว"],
  updated: ["Playlist updated · Same QR", "อัปเดตแล้ว ใช้ QR เดิมได้"],
  lost: [
    "Sender disconnected. Close duplicate tabs or restart DropStream.",
    "ขาดการเชื่อมต่อ ปิดแท็บซ้ำหรือเปิด DropStream ใหม่",
  ],
  invalid: [
    "Skipped duplicate, empty or unsupported files.",
    "ข้ามไฟล์ซ้ำ ไฟล์ว่าง หรือชนิดที่ไม่รองรับ",
  ],
  user: ["Username", "ชื่อผู้ใช้"],
  live: ["Sharing on your local network", "กำลังแชร์ในเครือข่าย"],
  stopped: ["Sharing stopped", "หยุดแชร์แล้ว"],
  unreadable: [
    "Cannot read this file. Remove and add it again.",
    "อ่านไฟล์ไม่ได้ กรุณาเอาออกและเพิ่มใหม่",
  ],
};
let th = navigator.language.startsWith("th"),
  items = [],
  session = null,
  mode = "browser";
const tr = (k) => words[k][th ? 1 : 0],
  say = (k) => ($("status").textContent = tr(k));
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
    d.textContent = file.name;
    sz.textContent = (file.size / 1048576).toFixed(1) + " MB";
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
  $("credentials").textContent = session?.pin
    ? tr("user") + " drop · PIN " + session.pin
    : "";
  if (session) {
    $("qr").src = "data:image/png;base64," + session[mode];
    $("url").value = mode === "browser" ? session.page : session.url;
  } else {
    $("qr").removeAttribute("src");
    $("url").value = "";
  }
}
function localize() {
  document.documentElement.lang = th ? "th" : "en";
  $("lang").textContent = th ? "EN" : "ไทย";
  document
    .querySelectorAll("[data-t]")
    .forEach((e) => (e.textContent = tr(e.dataset.t)));
  $("status").textContent = "";
  render();
}
$("lang").onclick = () => {
  th = !th;
  localize();
};
localize();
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
for (const id of ["browser", "vlc", "http"])
  $(id).onclick = () => {
    mode = id;
    for (const k of ["browser", "vlc", "http"])
      $(k).setAttribute("aria-pressed", String(k === mode));
    render();
  };
$("copy").onclick = async () => {
  try {
    await navigator.clipboard.writeText($("url").value);
    say("copied");
  } catch {
    $("url").select();
  }
};
