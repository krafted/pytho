// Keep example runs isolated from the full editor and interruptible with Stop.
self.onmessage = async ({ data: code }) => {
    const indexURL = new URL(import.meta.env.VITE_PYODIDE_BASE_URL || "/pyodide/", self.location.origin);
    let output = "";
    function write(line) {
        if (output.length < 10000) output += line + "\n";
    }
    try {
        await import(/* @vite-ignore */ new URL("pyodide.js", indexURL).href);
        const python = await self.loadPyodide({ indexURL: indexURL.href, stdout: write, stderr: write });
        await python.runPythonAsync(code);
    } catch (error) {
        write(error.message);
    }
    self.postMessage(output.trimEnd());
};
