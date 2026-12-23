<template>
    <section aria-label="Try Python" class="demo min-w-0 overflow-hidden rounded-2xl font-mono">
        <div class="flex items-center justify-between px-5 py-3 border-b border-white/10">
            <span class="flex items-center gap-3 text-sm">
                <span class="text-yellow-300 font-bold">&gt;_</span> main.py
            </span>
            <button class="flex items-center gap-2 rounded-md px-4 py-2 text-sm font-semibold"
                :class="running ? 'bg-red-300' : 'bg-yellow-300 hover:bg-yellow-200'"
                @click="running ? stop() : run()">
                <svg width="12" height="12" viewBox="0 0 12 12" fill="currentColor">
                    <path :d="running ? 'M1 1h10v10H1z' : 'M1 0l10 6L1 12z'" />
                </svg>
                {{ running ? "Stop" : "Run" }}
            </button>
        </div>
        <div ref="editor" class="code" />
        <div class="console px-5 py-4 border-t border-white/10">
            <h2 class="text-xs uppercase tracking-widest text-slate-400">Output</h2>
            <pre aria-live="polite" class="mt-2 overflow-auto whitespace-pre-wrap break-words">{{ output }}</pre>
        </div>
    </section>
</template>

<script setup>
import { onMounted, onBeforeUnmount, ref } from "vue";
import CodeMirror from "codemirror";
import workerUrl from "@/Utils/landing.worker.js?worker&url";
import "codemirror/mode/python/python";

const example = `def greet(name):
    return f"Hello, {name}!"

for name in ["World", "Pytho"]:
    print(greet(name))`;
const editor = ref(null);
const output = ref("Hello, World!\nHello, Pytho!");
const running = ref(false);
let code;
let worker;

onMounted(() => {
    code = CodeMirror(editor.value, {
        value: example,
        mode: "python",
        theme: "landing",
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
    worker = new Worker(workerUrl, { type: "module" });
    worker.onmessage = ({ data }) => {
        output.value = data || "No output";
        dispose();
    };
    worker.onerror = () => {
        output.value = "Could not load Python. Try again.";
        dispose();
    };
    worker.postMessage(code.getValue());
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
    background: #152634;
    color: #edf6ff;
    box-shadow: 0 6px 0 #091a26, 0 22px 36px -12px #18344c55;
    border: 2px solid #091a26;
    font-size: clamp(13px, 1.2vw, 16px);
}
button { color: #102b38; }
.code { height: 13em; line-height: 1.85; }
.code :deep(.CodeMirror) { color: inherit; padding-top: 1em; }
.code :deep(.CodeMirror-gutters) { background: #152634; border: none; }
.code :deep(.CodeMirror-linenumber) { color: #8597aa; padding-left: 6px; }
.code :deep(.CodeMirror-cursor) { border-color: white; }
.code :deep(.CodeMirror-selected) { background: #345471; }
.code :deep(.cm-keyword) { color: #fa93bc; }
.code :deep(.cm-def), .code :deep(.cm-builtin) { color: #83cbff; }
.code :deep(.cm-string) { color: #a6e3ab; }
.code :deep(.cm-number) { color: #ffcf6d; }
.console { background: #0e1c28; color: #a6e3ab; }
pre { height: 3.5em; line-height: 1.65; }
@media (max-width: 420px) {
    .demo { font-size: 12px; }
    .code :deep(.CodeMirror-gutter) { padding-inline: 0; }
}
</style>
