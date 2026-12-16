// Special thanks to https://github.com/niklasmh/client-side-python-runner for the majority of this code.

const defaultPythonEngine = "pyodide";

// Where the Pyodide build is served from. Defaults to the copy vendored in
// public/; set VITE_PYODIDE_BASE_URL (with a trailing slash) to use a CDN.
const pyodideBaseUrl = import.meta.env.VITE_PYODIDE_BASE_URL || "/pyodide/";

// Browser turtle for Pyodide: basthon-turtle (GPL-3.0-or-later), vendored in
// public/basthon-turtle/. Its Python side sends drawing commands through a JS
// transport; after a run we show the drawing's SVG snapshot in the canvas.
const turtleBaseUrl = "/basthon-turtle/";
const turtlePackageFiles = [
    "__init__.py",
    "_notebook.py",
    "_pyodide.py",
    "_standalone.py",
    "_startup.py",
    "svg.py",
];

window.pythonRunner = window.pythonRunner || {
    loadedEngines: {},
    loadingEngines: {},
    loadingScripts: {},
    debug: false, // Turn on logging of important actions
    debugFunction: null,
    currentEngine: defaultPythonEngine,
    options: {
        output: console.log,
        error: null,
        input: window.prompt,
        pythonVersion: 3,
        storeStateBetweenRuns: true,
        onLoading: (engine) => {},
        onLoaded: (engine) => {},
    },
};

const log = function (input, color = "#aaa", style = "font-weight:bold") {
    console.log("%c" + input, `color:${color}${style}`);
    if (window.pythonRunner.debugFunction)
        window.pythonRunner.debugFunction(input + "\n");
};

window.pythonRunner.hasEngine = function (engine) {
    return engine in window.pythonRunner.loadedEngines;
};

window.pythonRunner.isLoadingEngine = function (engine) {
    return engine in window.pythonRunner.loadingEngines;
};

window.pythonRunner.setOptions = function (options) {
    window.pythonRunner.options = {
        ...window.pythonRunner.options,
        ...options,
    };
};

window.pythonRunner.setEngine = async function (engine) {
    if (!window.pythonRunner.hasEngine(engine)) {
        if (!(await window.pythonRunner.loadEngine(engine))) {
            return false;
        }
    }
    window.pythonRunner.currentEngine = engine;
    if (window.pythonRunner.debug)
        log("Using the " + engine + " engine", "orange");
    return true;
};

async function loadScript(url, timeout = 20000) {
    return new Promise((resolve, reject) => {
        if (url in window.pythonRunner.loadingScripts) {
            resolve(false);
            return;
        }

        window.pythonRunner.loadingScripts[url] = true;

        const script = document.createElement("script");
        script.async = true;
        script.src = url;
        document.head.appendChild(script);

        const timeoutID = setTimeout(() => {
            window.pythonRunner.loadingScripts[url] = false;
            reject("Used too much time to load " + url);
        }, timeout);

        script.addEventListener("error", () => {
            window.pythonRunner.loadingScripts[url] = false;
            reject("An error occured when loading script: " + url);
        });

        script.addEventListener("load", () => {
            window.pythonRunner.loadingScripts[url] = false;
            clearTimeout(timeoutID);
            resolve(true);
        });
    });
}

async function untilTheEngineIsLoaded(engine) {
    if (!window.pythonRunner.loadedEngines[engine]) {
        return await new Promise((resolve, reject) => {
            window.pythonRunner.loadingEngines[engine].push((couldNotLoad) => {
                if (couldNotLoad) reject();
                else resolve();
            });
        });
    } else {
        return;
    }
}

function interpretErrorMessage(error, code, engine) {
    const codeLines = code.split("\n");

    let type = null;
    let message = null;
    let line = null;
    let lineNumber = null;
    let columnNumber = null;

    if (engine === "pyodide") {
        const lines = error.message.trim().split("\n");
        const lastLine = lines.pop();
        // Get error type
        [type, ...message] = lastLine.split(": ");
        message = message.join(": ");

        // Get context information if it exists
        const secondLastLine = lines.pop();
        if (/^ +\^/.test(secondLastLine)) {
            // We now know the line above has line information
            const thirdLastLine = lines.pop();
            columnNumber = thirdLastLine.length - 4;

            // We can also now get line number
            const fourthLastLine = lines.pop();
            const extractLineNumber = new RegExp("line ([0-9]+)");
            try {
                lineNumber = parseInt(
                    extractLineNumber.exec(fourthLastLine)[1]
                );

                // As we now have the line number we can get the line too
                line = codeLines[lineNumber - 1];
            } catch (ex) {}
        } else if (/^  \[/.test(secondLastLine)) {
            // We now know the line above has line number
            const thirdLastLine = lines.pop();
            const extractLineNumber = new RegExp("line ([0-9]+)");
            try {
                lineNumber = parseInt(extractLineNumber.exec(thirdLastLine)[1]);

                // As we now have the line number we can get the line too
                line = codeLines[lineNumber - 1];
            } catch (ex) {}
        } else {
            const extractLineNumber = new RegExp("line ([0-9]+)");
            try {
                lineNumber = parseInt(
                    extractLineNumber.exec(secondLastLine)[1]
                );

                // As we now have the line number we can get the line too
                line = codeLines[lineNumber - 1];
            } catch (ex) {}
        }
    }

    return {
        columnNumber,
        engine,
        error,
        getNLinesAbove: (n) =>
            lineNumber === null
                ? []
                : codeLines.slice(lineNumber - 1 - n, lineNumber - 1),
        getNLinesBelow: (n) =>
            lineNumber === null
                ? []
                : codeLines.slice(lineNumber, lineNumber + n),
        line,
        lineNumber,
        message,
        type,
    };
}
// Formats a value the way Python's print() shows it.
function reprForPrint(value) {
    if (value === undefined) return "None"; // Python None arrives as undefined
    if (value && typeof value === "object" && typeof value.toJs === "function") {
        const text = value.toString();
        value.destroy?.();
        return text;
    }
    if (typeof value === "boolean") return value ? "True" : "False";
    return String(value);
}

async function installTurtle(pyodide) {
    // Route turtle drawing commands to a no-op transport; the finished
    // drawing is read back as SVG after the program ends.
    pyodide.registerJsModule("basthon_turtle_transport", {
        emit: () => {},
        set_event_handler: () => {},
    });
    const sitePackages = pyodide.runPython(
        "import site; site.getsitepackages()[0]"
    );
    const files = await Promise.all(
        turtlePackageFiles.map(async (name) => {
            const response = await fetch(`${turtleBaseUrl}basthon/turtle/${name}`);
            if (!response.ok)
                throw new Error(`Could not load turtle file ${name}`);
            return [name, await response.text()];
        })
    );
    const alias = await fetch(`${turtleBaseUrl}turtle.py`);
    if (!alias.ok) throw new Error("Could not load turtle.py");
    pyodide.FS.mkdirTree(`${sitePackages}/basthon/turtle`);
    for (const [name, text] of files) {
        pyodide.FS.writeFile(`${sitePackages}/basthon/turtle/${name}`, text);
    }
    pyodide.FS.writeFile(`${sitePackages}/turtle.py`, await alias.text());
}

// basthon-turtle's SVG snapshot already describes the whole drawing as SMIL
// animations: lines grow from their start to their end, and the turtle moves
// and turns along with them, each step starting when the previous one ends
// ("<id>.end"). Two things stop that from playing as inserted:
//   1. The snapshot's serializer lowercases attribute names (attributename),
//      and SVG animation attributes are case-sensitive.
//   2. The snapshot drops the timing animation (id "<scene>_0", begin="0s")
//      that starts the chain, so nothing ever begins.
// Parsing as XML keeps the names we restore, and putting the timing animation
// back lets the drawing animate like classic turtle. turtle.speed() is already
// baked into the durations (speed 0 uses 1ms steps, i.e. instant).
const turtleAnimationTags = new Set([
    "animate",
    "animatetransform",
    "animatemotion",
    "set",
]);
const turtleAttributeNames = {
    attributename: "attributeName",
    attributetype: "attributeType",
    preserveaspectratio: "preserveAspectRatio",
    repeatcount: "repeatCount",
    repeatdur: "repeatDur",
    calcmode: "calcMode",
    keytimes: "keyTimes",
    keysplines: "keySplines",
};

// Long drawings are sped up so the whole animation stays within this.
const turtleMaxAnimationMs = 10000;

function parseTurtleDuration(value) {
    if (!value) return 0;
    const match = /^\s*([\d.]+)\s*(ms|s|min)?\s*$/.exec(value);
    if (!match) return 0;
    const n = parseFloat(match[1]);
    if (match[2] === "ms") return n;
    if (match[2] === "min") return n * 60000;
    return n * 1000;
}

function formatTurtleDuration(ms) {
    return Math.max(ms, 0.001).toFixed(3) + "ms";
}

function animateTurtleDrawing(target, svgText) {
    const doc = new DOMParser().parseFromString(svgText, "image/svg+xml");
    const svg = doc.documentElement;
    if (!svg || svg.nodeName !== "svg" || doc.querySelector("parsererror")) {
        target.innerHTML = svgText;
        finishTurtleDrawing(target);
        return;
    }

    const animations = [...svg.querySelectorAll("*")].filter((el) =>
        turtleAnimationTags.has(el.tagName.toLowerCase())
    );
    for (const el of [svg, ...svg.querySelectorAll("*")]) {
        for (const attr of [...el.attributes]) {
            const fixed = turtleAttributeNames[attr.name];
            if (fixed) {
                el.removeAttribute(attr.name);
                el.setAttribute(fixed, attr.value);
            }
        }
    }

    // Find the missing timing animation's id from the ".end" references.
    const ids = new Set(
        animations.map((a) => a.getAttribute("id")).filter(Boolean)
    );
    const missing = new Set();
    for (const animation of animations) {
        const begin = animation.getAttribute("begin") || "";
        for (const part of begin.split(";")) {
            const ref = /^([\w.-]+)\.(end|begin)/.exec(part.trim());
            if (ref && !ids.has(ref[1])) missing.add(ref[1]);
        }
    }
    for (const id of missing) {
        const timing = doc.createElementNS("http://www.w3.org/2000/svg", "animate");
        timing.setAttribute("id", id);
        timing.setAttribute("attributeName", "opacity");
        timing.setAttribute("begin", "0s");
        timing.setAttribute("dur", "1ms");
        timing.setAttribute("fill", "freeze");
        svg.insertBefore(timing, svg.firstChild);
        animations.push(timing);
    }

    capTurtleAnimation(animations);

    target.replaceChildren(document.importNode(svg, true));
}

// Estimate when the last animation ends by following the begin chain, and
// scale every duration down by the same factor if that exceeds the cap.
function capTurtleAnimation(animations) {
    const byId = new Map();
    for (const a of animations) {
        const id = a.getAttribute("id");
        if (id) byId.set(id, a);
    }
    const ends = new Map();
    const endOf = (a, seen = new Set()) => {
        if (ends.has(a)) return ends.get(a);
        if (seen.has(a)) return 0;
        seen.add(a);
        let start = 0;
        const begin = (a.getAttribute("begin") || "0s").split(";")[0].trim();
        const ref = /^([\w.-]+)\.(end|begin)/.exec(begin);
        if (ref && byId.has(ref[1])) {
            const other = byId.get(ref[1]);
            const otherEnd = endOf(other, seen);
            start =
                ref[2] === "end"
                    ? otherEnd
                    : otherEnd - parseTurtleDuration(other.getAttribute("dur"));
        } else if (!ref) {
            start = parseTurtleDuration(begin);
        }
        const end = start + parseTurtleDuration(a.getAttribute("dur"));
        ends.set(a, end);
        return end;
    };
    let total = 0;
    for (const a of animations) total = Math.max(total, endOf(a));
    if (total <= turtleMaxAnimationMs) return;
    const factor = turtleMaxAnimationMs / total;
    for (const a of animations) {
        const dur = parseTurtleDuration(a.getAttribute("dur"));
        if (dur > 0) a.setAttribute("dur", formatTurtleDuration(dur * factor));
    }
}

// basthon-turtle's SVG snapshot stores each line at its start point and moves
// it to its end point with SMIL animation, which does not play when the SVG is
// inserted with innerHTML. Apply each animation's final value instead.
function finishTurtleDrawing(target) {
    const animations = [
        ...target.querySelectorAll("animate, animateTransform"),
    ];
    for (const animation of animations) {
        const parent = animation.parentElement;
        const to = animation.getAttribute("to");
        if (!parent || to === null) continue;
        if (animation.tagName.toLowerCase() === "animatetransform") {
            const type = animation.getAttribute("type") || "translate";
            parent.setAttribute("transform", `${type}(${to})`);
        } else {
            const name = animation.getAttribute("attributeName");
            if (name) parent.setAttribute(name, to);
        }
    }
    for (const animation of target.querySelectorAll(
        "animate, animateTransform, animateMotion"
    )) {
        animation.remove();
    }
}

window.pythonRunner.loadEngine = async function (
    engine = window.pythonRunner.currentEngine,
    { useEngine = false } = {}
) {
    if (window.pythonRunner.debug) log("Loading " + engine + "...");
    if (window.pythonRunner.hasEngine(engine)) {
        if (useEngine) window.pythonRunner.currentEngine = engine;
        return true;
    }
    if (useEngine) window.pythonRunner.currentEngine = engine;
    if (window.pythonRunner.isLoadingEngine(engine)) {
        try {
            await untilTheEngineIsLoaded(engine);
            return true;
        } catch (err) {
            return false;
        }
    }

    switch (engine) {
        case "pyodide": {
            window.pythonRunner.loadingEngines.pyodide = [];
            window.pythonRunner.options.onLoading(engine);

            let scriptWasLoaded = false;
            try {
                scriptWasLoaded = await loadScript(`${pyodideBaseUrl}pyodide.js`);
            } catch (err) {
                scriptWasLoaded = false;
            }
            if (!scriptWasLoaded) {
                for (const job of window.pythonRunner.loadingEngines[engine])
                    await job(true);
                delete window.pythonRunner.loadingEngines[engine];
                return false;
            }

            const pyodide = await window.loadPyodide({
                indexURL: pyodideBaseUrl,
            });
            window.pyodide = pyodide;

            pyodide.globals.set("print", (...args) => {
                // Pyodide passes keyword arguments (sep, end, ...) as a plain
                // object only when the call supplies them.
                let kwargs = {};
                const last = args[args.length - 1];
                if (
                    args.length &&
                    last !== null &&
                    typeof last === "object" &&
                    Object.getPrototypeOf(last) === Object.prototype &&
                    ["sep", "end", "file", "flush"].some((k) => k in last)
                ) {
                    kwargs = args.pop();
                }
                const sep =
                    "sep" in kwargs && kwargs.sep !== null ? kwargs.sep : " ";
                const end =
                    "end" in kwargs && kwargs.end !== null ? kwargs.end : "\n";
                const content = args.map(reprForPrint).join(sep) + end;
                window.pythonRunner.options.output(content);
            });

            let turtleReady = null;

            window.pythonRunner.loadedEngines[engine] = {
                engine,
                pyodide,
                predefinedVariables: [],
                newVariables: [],
                runCode: async (
                    code,
                    {
                        updateVariables = window.pythonRunner.options
                            .storeStateBetweenRuns,
                        clearVariablesBeforeRun = !window.pythonRunner.options
                            .storeStateBetweenRuns,
                        variables = null,
                        canvas = null,
                    } = {}
                ) => {
                    try {
                        if (clearVariablesBeforeRun) {
                            window.pythonRunner.loadedEngines[
                                engine
                            ].clearVariables();
                        }
                        if (variables) {
                            Object.entries(variables).forEach(
                                ([name, value]) => pyodide.globals.set(name, value)
                            );
                        }
                        if (canvas) {
                            turtleReady ??= installTurtle(pyodide);
                            await turtleReady;
                            // Start each turtle run from a fresh screen.
                            pyodide.runPython(`import sys
for _name in [m for m in sys.modules if m == "turtle" or m == "basthon" or m.startswith("basthon.")]:
    del sys.modules[_name]`);
                        }
                        const result = await pyodide.runPythonAsync(code);
                        if (canvas) {
                            const target =
                                typeof canvas === "string"
                                    ? document.getElementById(canvas)
                                    : canvas;
                            const svg = pyodide.runPython(
                                "import turtle as _t; _t.Screen()._svg_snapshot()"
                            );
                            if (target) {
                                animateTurtleDrawing(target, svg);
                                const el = target.querySelector("svg");
                                if (el) {
                                    el.style.maxWidth = "100%";
                                    el.style.height = "auto";
                                }
                            }
                        }
                        // Update variables
                        if (updateVariables) {
                            window.pythonRunner.loadedEngines[
                                engine
                            ].newVariables = Object.keys(
                                pyodide.runPython("vars()")
                            )
                                .filter(
                                    (name) =>
                                        !window.pythonRunner.loadedEngines[
                                            engine
                                        ].predefinedVariables.includes(name)
                                )
                                .reduce(
                                    (acc, name) => ({
                                        ...acc,
                                        [name]: pyodide.globals.get(name),
                                    }),
                                    {}
                                );
                        }
                        // Return the result
                        return result;
                    } catch (ex) {
                        if (
                            typeof window.pythonRunner.options.error ===
                            "function"
                        ) {
                            window.pythonRunner.options.error(
                                interpretErrorMessage(ex, code, engine)
                            );
                        } else {
                            throw interpretErrorMessage(ex, code, engine);
                        }
                    }
                },
                getVariable: async (name) => pyodide.globals.get(name),
                getVariables: async (
                    includeValues = false,
                    filter = null,
                    onlyShowNewVariables = true
                ) => {
                    let variables = Object.entries(pyodide.runPython("vars()"));
                    if (onlyShowNewVariables) {
                        variables = variables.filter(
                            ([name]) =>
                                !window.pythonRunner.loadedEngines[
                                    engine
                                ].predefinedVariables.includes(name)
                        );
                    }
                    if (filter) {
                        if (typeof filter === "function") {
                            variables = variables.filter(([name]) =>
                                filter(name)
                            );
                        } else {
                            if (Array.isArray(filter)) {
                                variables = variables.filter(([name]) =>
                                    filter.includes(name)
                                );
                            } else {
                                variables = variables.filter(([name]) =>
                                    filter.test(name)
                                );
                            }
                        }
                    }
                    if (includeValues) {
                        return variables.reduce(
                            (acc, [name, value]) => ({ ...acc, [name]: value }),
                            {}
                        );
                    }
                    return variables.map(([name]) => name);
                },
                setVariable: async (name, value) => {
                    try {
                        pyodide.globals.set(name, value);
                    } catch (ex) {}
                    window.pythonRunner.loadedEngines[engine].newVariables[
                        name
                    ] = value;
                },
                setVariables: async (variables) => {
                    Object.entries(variables).forEach(([name, value]) => {
                        try {
                            pyodide.globals.set(name, value);
                        } catch (ex) {}
                        window.pythonRunner.loadedEngines[engine].newVariables[
                            name
                        ] = value;
                    });
                },
                clearVariable: async (name) => {
                    try {
                        if (pyodide.globals.has(name)) pyodide.globals.delete(name);
                    } catch (ex) {}
                    if (
                        name in
                        window.pythonRunner.loadedEngines[engine].newVariables
                    ) {
                        delete window.pythonRunner.loadedEngines[engine]
                            .newVariables[name];
                    }
                },
                clearVariables: async () => {
                    for (const name of Object.keys(
                        window.pythonRunner.loadedEngines[engine].newVariables
                    )) {
                        try {
                            if (pyodide.globals.has(name))
                                pyodide.globals.delete(name);
                        } catch (ex) {}
                    }
                    window.pythonRunner.loadedEngines[engine].newVariables = {};
                },
            };
            window.pythonRunner.loadedEngines[engine].predefinedVariables =
                Object.keys(pyodide.runPython("vars()"));
            if (window.pythonRunner.debug)
                log("Successfully loaded " + engine + "!", "lime");
            for (let job of window.pythonRunner.loadingEngines[engine]) {
                await job();
            }
            delete window.pythonRunner.loadingEngines[engine];
            window.pythonRunner.options.onLoaded(engine);
            return true;
        }

        default:
            if (window.pythonRunner.debug) log("Could not find " + engine);
            return false;
    }
};
window.pythonRunner.loadEngines = async function (engines) {
    return await Promise.all(engines.map(window.pythonRunner.loadEngine));
};

window.pythonRunner.runCode = async function (code, options = {}) {
    const { use: specificEngine = window.pythonRunner.currentEngine } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[specificEngine].runCode(
        code,
        options
    );
};

window.pythonRunner.getVariable = async function (name, options = {}) {
    const { use: specificEngine = window.pythonRunner.currentEngine } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[specificEngine].getVariable(
        name
    );
};

window.pythonRunner.getVariables = async function (
    options = {
        includeValues: false,
        filter: null,
        onlyShowNewVariables: true,
    }
) {
    const {
        use: specificEngine = window.pythonRunner.currentEngine,
        includeValues = false,
        filter = null,
        onlyShowNewVariables = true,
    } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[specificEngine].getVariables(
        includeValues,
        filter,
        onlyShowNewVariables
    );
};

window.pythonRunner.setVariable = async function (name, value, options = {}) {
    const { use: specificEngine = window.pythonRunner.currentEngine } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[specificEngine].setVariable(
        name,
        value
    );
};

window.pythonRunner.setVariables = async function (variables, options = {}) {
    const { use: specificEngine = window.pythonRunner.currentEngine } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[specificEngine].setVariables(
        variables
    );
};

window.pythonRunner.clearVariable = async function (name, options = {}) {
    const { use: specificEngine = window.pythonRunner.currentEngine } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[
        specificEngine
    ].clearVariable(name);
};

window.pythonRunner.clearVariables = async function (options = {}) {
    const { use: specificEngine = window.pythonRunner.currentEngine } = options;

    if (!window.pythonRunner.hasEngine(specificEngine)) {
        const didLoad = await window.pythonRunner.loadEngine(specificEngine);
        if (!didLoad) {
            throw new Error("Could not find the " + specificEngine + " engine");
        }
    }

    return await window.pythonRunner.loadedEngines[
        specificEngine
    ].clearVariables();
};

const pythonRunner = window.pythonRunner;

export const setEngine = pythonRunner.setEngine;
export const loadEngine = pythonRunner.loadEngine;
export const loadEngines = pythonRunner.loadEngines;
export const runCode = pythonRunner.runCode;
export const setOptions = pythonRunner.setOptions;
export const getVariable = pythonRunner.getVariable;
export const getVariables = pythonRunner.getVariables;
export const setVariable = pythonRunner.setVariable;
export const setVariables = pythonRunner.setVariables;
export const clearVariable = pythonRunner.clearVariable;
export const clearVariables = pythonRunner.clearVariables;

export default pythonRunner;
