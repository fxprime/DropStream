// Both pages use the same bundled strings. Never send language preferences over the network.
function matchLanguage(tags) {
  for (const tag of tags) {
    const [base, ...parts] = tag.toLowerCase().split("-");
    if (base === "zh") {
      if (parts.includes("hans")) return "zh-Hans";
      return parts.some((x) => ["hant", "tw", "hk", "mo"].includes(x))
        ? "zh-Hant"
        : "zh-Hans";
    }
    if (base === "pt") return "pt-BR";
    if (Object.hasOwn(messages, base)) return base;
  }
  return "en";
}
let locale = matchLanguage(
  navigator.languages?.length ? navigator.languages : [navigator.language],
);
const storageKey = "dropstream.language";
try {
  const saved = localStorage.getItem(storageKey);
  if (Object.hasOwn(messages, saved)) locale = saved;
} catch {}
const tr = (key) => messages[locale][key] ?? messages.en[key];
function setupLanguage(render) {
  const select = document.getElementById("lang");
  for (const [key, words] of Object.entries(messages)) {
    const option = new Option(words.name, key);
    option.lang = key;
    option.dir = "auto";
    select.add(option);
  }
  function apply() {
    document.documentElement.lang = locale;
    document.documentElement.dir = locale === "ar" ? "rtl" : "ltr";
    select.value = locale;
    document.getElementById("language").textContent = tr("language");
    render();
  }
  select.onchange = () => {
    locale = select.value;
    try {
      localStorage.setItem(storageKey, locale);
    } catch {}
    apply();
  };
  apply();
}
