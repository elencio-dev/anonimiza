// Runs the library in the page. The text is never sent: the Content-Security-Policy
// in the HTML only allows connections to this site, which has no server code.
const $ = (id) => document.getElementById(id);
const demo = $("demo"), input = $("input"), output = $("output"), context = $("context");
const status = $("status"), copy = $("copy"), reset = $("reset");
const say = demo.dataset;
const base = new URL(".", import.meta.url);
const example = input.value;
let safe = "", timer;

function show(text) {
  output.replaceChildren(...text.split(/(\[[A-Z]+_\d+\])/).map((part, i) => {
    if (i % 2 === 0) return part;
    const mark = document.createElement("mark");
    mark.textContent = part;
    return mark;
  }));
}

// Screen readers read the message again each time it is written.
function tell(message) {
  if (status.textContent !== message) status.textContent = message;
}

function update() {
  const [text, found] = window.anonymize(input.value, context.checked);
  safe = text;
  show(text);
  const count = found === 0 ? say.none : found === 1 ? say.one : say.many.replace("{n}", found);
  tell(input.value.trim() === "" ? "" : `${count} ${context.checked ? say.check : say.off}`);
  copy.disabled = text === "";
}

function ready() {
  input.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(update, 200);
  });
  context.addEventListener("change", update);
  reset.addEventListener("click", () => {
    input.value = example;
    update();
  });
  copy.addEventListener("click", async () => {
    clearTimeout(timer);
    update();
    try {
      await navigator.clipboard.writeText(safe);
      tell(say.copied);
    } catch {
      getSelection().selectAllChildren(output);
      tell(say.select);
    }
  });
  input.readOnly = false;
  context.disabled = reset.disabled = false;
  update();
}

status.textContent = say.loading;
try {
  document.addEventListener("anonimiza-ready", ready, { once: true });
  const go = new Go();
  const response = await fetch(new URL("anonimiza.wasm", base));
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
  go.run(instance);
} catch (error) {
  console.error(error);
  status.textContent = say.error;
}
