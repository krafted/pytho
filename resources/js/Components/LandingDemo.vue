<template>
    <section aria-label="Try Python" class="demo grid overflow-hidden rounded-xl border border-gray-200 bg-white font-mono dark:border-gray-700 dark:bg-gray-900 md:grid-cols-2">
        <div class="min-w-0">
            <div class="toolbar">
                <h2>Editor</h2>
                <button class="flex items-center gap-2 rounded-md px-3 py-1.5 font-sans text-sm font-medium text-gray-800 hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-800"
                    @click="running ? stop() : run()">
                    <svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true">
                        <circle cx="12" cy="12" r="10" fill="none" stroke="currentColor" stroke-width="1.6" />
                        <path :d="running ? 'M9 9h6v6H9z' : 'M10 7.5l7 4.5-7 4.5z'" fill="currentColor" />
                    </svg>
                    {{ running ? "Stop" : "Run" }}
                </button>
            </div>
            <div ref="editor" class="code" />
        </div>
        <div class="min-w-0 border-t border-gray-200 dark:border-gray-700 md:border-l md:border-t-0">
            <div class="toolbar">
                <h2>Output</h2>
                <button class="rounded-md p-2 hover:bg-gray-100 dark:hover:bg-gray-800" title="Clear output" aria-label="Clear output"
                    :disabled="running" @click="output = ''">
                    <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true">
                        <path d="M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7" />
                    </svg>
                </button>
            </div>
            <pre aria-live="polite" class="overflow-auto whitespace-pre-wrap break-words px-6 py-5 text-gray-700 dark:text-gray-300">{{ output }}</pre>
        </div>
    </section>
</template>

<script setup>
import { onMounted, onBeforeUnmount, ref } from "vue";
import CodeMirror from "codemirror";
import "codemirror/mode/python/python";

const example = `# Commits this week
days = ["Mon", "Tue", "Wed", "Thu", "Fri"]
commits = [4, 9, 6, 12, 7]

for day, count in zip(days, commits):
    bar = "▰" * count
    print(f"{day}  {bar}  {count}")`;

const editor = ref(null);
const output = ref(`Mon  ▰▰▰▰  4
Tue  ▰▰▰▰▰▰▰▰▰  9
Wed  ▰▰▰▰▰▰  6
Thu  ▰▰▰▰▰▰▰▰▰▰▰▰  12
Fri  ▰▰▰▰▰▰▰  7`);
const running = ref(false);
let code;
let worker;

onMounted(() => {
    code = CodeMirror(editor.value, {
        value: example,
        mode: "python",
        theme: "custom",
        lineWrapping: true,
        screenReaderLabel: "Edit Python example",
        lineNumbers: true,
        indentUnit: 4,
        extraKeys: { Tab: false, "Shift-Tab": false, "Ctrl-Enter": run, "Cmd-Enter": run },
    });
    document.fonts.ready.then(() => code.refresh());
    code.on("change", () => {
        if (!running.value) output.value = "Run to see output";
    });
});

function run() {
    if (running.value) return;
    running.value = true;
    output.value = "Running…";
    try {
        // The worker entry must share the page origin even when Vite runs on another port.
        worker = new Worker("/landing.worker.js", { type: "module" });
    } catch {
        output.value = "Could not start Python. Try again.";
        running.value = false;
        return;
    }
    worker.onmessage = ({ data }) => {
        output.value = data || "No output";
        dispose();
    };
    worker.onerror = () => {
        output.value = "Could not load Python. Try again.";
        dispose();
    };
    worker.postMessage({ code: code.getValue(), baseUrl: import.meta.env.VITE_PYODIDE_BASE_URL });
}

function dispose() {
    worker?.terminate();
    running.value = false;
}

function stop() {
    dispose();
    output.value = "Stopped";
}

onBeforeUnmount(dispose);
</script>

<style scoped>
.demo {
    font-size: clamp(13px, 1.2vw, 16px);
    line-height: 1.9;
    box-shadow: 0 20px 55px -24px rgb(0 0 0 / .17), 0 3px 8px rgb(0 0 0 / .04);
}
.toolbar {
    @apply flex h-12 items-center justify-between border-b border-gray-100 pl-5 pr-3 text-xs uppercase text-gray-600 dark:border-gray-800 dark:text-gray-400;
}
.code, pre { height: 17em; }
.code :deep(.CodeMirror-lines) { padding-top: 1.25rem; }
.code :deep(.CodeMirror-code > div) { padding-right: 0; }
.code :deep(.CodeMirror-linenumber) { @apply text-gray-400 dark:text-gray-500; }
@media (max-width: 950px) {
    .code { height: 20em; }
    .code :deep(.CodeMirror-gutter) { padding-inline: 0; }
    .code :deep(.CodeMirror-linenumber) { padding-left: 4px; }
}
@media (max-width: 767px) {
    pre { height: 13em; }
}
</style>
