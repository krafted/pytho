// Keep example runs isolated from the full editor and interruptible with Stop.
self.onmessage = async ({ data: code }) => {
    const indexURL = new URL(import.meta.env.VITE_PYODIDE_BASE_URL || "/pyodide/", self.location.origin);
    const limit = 10000;
    let output = "";
    const decoder = new TextDecoder();
    function write(bytes) {
        if (output.length <= limit) {
            const text = decoder.decode(bytes, { stream: true });
            output += text.slice(0, limit + 1 - output.length);
        }
        return bytes.length;
    }
    try {
        await import(/* @vite-ignore */ new URL("pyodide.js", indexURL).href);
        const python = await self.loadPyodide({ indexURL: indexURL.href });
        python.setStdout({ write });
        python.setStderr({ write });
        try {
            await python.runPythonAsync(code);
        } finally {
            python.runPython("import sys; sys.stdout.flush(); sys.stderr.flush()");
        }
    } catch (error) {
        output = formatOutput() + "\n" + error.message;
        self.postMessage(output.trim());
        return;
    }
    self.postMessage(formatOutput());

    function formatOutput() {
        if (output.length > limit) return output.slice(0, limit) + "\n[Output truncated]";
        return output.trimEnd();
    }
};
