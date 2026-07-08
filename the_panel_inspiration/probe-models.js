#!/usr/bin/env bun

const DEFAULT_MODELS = [
  "arcee-ai/trinity-large-preview:free",
  "stepfun/step-3.5-flash:free",
  "z-ai/glm-4.5-air:free",
  "nvidia/nemotron-3-nano-30b-a3b:free",
  "arcee-ai/trinity-mini:free",
  "nvidia/nemotron-nano-9b-v2:free",
  "openai/gpt-oss-120b:free",
  "nvidia/nemotron-nano-12b-v2-vl:free",
  "meta-llama/llama-3.3-70b-instruct:free",
  "openai/gpt-oss-20b:free",
  "qwen/qwen3-coder:free",
  "qwen/qwen3-next-80b-a3b-instruct:free",
  "google/gemma-3-27b-it:free",
  "mistralai/mistral-small-3.1-24b-instruct:free",
  "cognitivecomputations/dolphin-mistral-24b-venice-edition:free",
  "nousresearch/hermes-3-llama-3.1-405b:free",
  "meta-llama/llama-3.2-3b-instruct:free",
  "google/gemma-3-4b-it:free",
  "google/gemma-3n-e4b-it:free",
  "google/gemma-3-12b-it:free",
];

function parseArgs(argv) {
  const out = {
    key: process.env.OPENROUTER_API_KEY || process.env.OR_API_KEY || "",
    baseUrl: process.env.OPENROUTER_BASE_URL || "https://openrouter.ai/api/v1",
    timeoutMs: 20000,
    delayMs: 1200,
    models: [],
    file: "",
  };

  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--key" && argv[i + 1]) out.key = argv[++i];
    else if (a === "--base-url" && argv[i + 1]) out.baseUrl = argv[++i];
    else if (a === "--timeout" && argv[i + 1])
      out.timeoutMs = Number(argv[++i]);
    else if (a === "--delay" && argv[i + 1]) out.delayMs = Number(argv[++i]);
    else if (a === "--model" && argv[i + 1]) out.models.push(argv[++i]);
    else if (a === "--file" && argv[i + 1]) out.file = argv[++i];
    else if (a === "--help" || a === "-h") out.help = true;
  }

  return out;
}

function usage() {
  console.log(`
Model Probe (OpenRouter-compatible)

Usage:
  bun probe-models.js --key <api_key> [--base-url <url>] [--delay <ms>] [--model <id> ...]
  bun probe-models.js --key <api_key> --file models.txt

Env vars:
  OPENROUTER_API_KEY   API key (used if --key not passed)
  OPENROUTER_BASE_URL  API base URL (default: https://openrouter.ai/api/v1)

Examples:
  bun probe-models.js --key sk-or-xxx
  bun probe-models.js --key sk-or-xxx --delay 1500
  bun probe-models.js --key sk-or-xxx --model openai/gpt-4o-mini --model arcee-ai/trinity-mini
  bun probe-models.js --key sk-or-xxx --file models.txt
`);
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function loadModels(args) {
  if (args.file) {
    const txt = await Bun.file(args.file).text();
    return txt
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter((s) => s && !s.startsWith("#"));
  }
  if (args.models.length > 0) return args.models;
  return DEFAULT_MODELS;
}

function normalize(baseUrl) {
  return baseUrl.replace(/\/+$/, "");
}

function classify(status, detail = "") {
  if (status === 200) return "available";
  if (status === 429) return "rate_limited";
  if (status === 404) return "missing";
  if (status === 401) return "unauthorized";
  if (status === 403) return "forbidden";
  if (status === 402) return "budget_exhausted";
  if (status === 400 && /not a valid model id/i.test(detail))
    return "invalid_model";
  return "error";
}

async function probeOne({ model, key, baseUrl, timeoutMs }) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  const started = Date.now();

  try {
    const res = await fetch(`${normalize(baseUrl)}/chat/completions`, {
      method: "POST",
      signal: controller.signal,
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${key}`,
      },
      body: JSON.stringify({
        model,
        messages: [{ role: "user", content: "ping" }],
        temperature: 0,
        max_tokens: 1,
      }),
    });

    let detail = "";
    try {
      const j = await res.json();
      detail = j?.error?.message || "";
    } catch {}

    return {
      model,
      status: res.status,
      state: classify(res.status, detail),
      ms: Date.now() - started,
      detail,
    };
  } catch (err) {
    const timedOut = String(err?.name || "")
      .toLowerCase()
      .includes("abort");
    return {
      model,
      status: timedOut ? 0 : -1,
      state: timedOut ? "timeout" : "network_error",
      ms: Date.now() - started,
      detail: String(err?.message || err),
    };
  } finally {
    clearTimeout(timer);
  }
}

function printSummary(results) {
  const counts = results.reduce((acc, r) => {
    acc[r.state] = (acc[r.state] || 0) + 1;
    return acc;
  }, {});
  console.log("\nSummary:");
  for (const [k, v] of Object.entries(counts)) {
    console.log(`  ${k}: ${v}`);
  }
}

function padRight(s, len) {
  return String(s).padEnd(len, " ");
}

function printTable(results) {
  const modelWidth = Math.max(
    "MODEL".length,
    ...results.map((r) => r.model.length),
  );
  const stateWidth = Math.max(
    "STATE".length,
    ...results.map((r) => r.state.length),
  );
  const head =
    `${padRight("MODEL", modelWidth)}  ` +
    `${padRight("STATE", stateWidth)}  ` +
    `${padRight("HTTP", 4)}  ` +
    `${padRight("LAT", 6)}  NOTE`;
  console.log(head);
  console.log("-".repeat(head.length));
  for (const r of results) {
    const note = r.detail ? r.detail : "";
    const code = r.status > 0 ? String(r.status) : "-";
    console.log(
      `${padRight(r.model, modelWidth)}  ${padRight(r.state, stateWidth)}  ${padRight(code, 4)}  ${padRight(`${r.ms}ms`, 6)}  ${note}`,
    );
  }
}

function printBuckets(results) {
  const usable = results.filter(
    (r) => r.state === "available" || r.state === "rate_limited",
  );
  const missing = results.filter(
    (r) => r.state === "missing" || r.state === "invalid_model",
  );
  const blocked = results.filter((r) =>
    [
      "unauthorized",
      "forbidden",
      "budget_exhausted",
      "timeout",
      "network_error",
      "error",
    ].includes(r.state),
  );

  console.log("\nReadable Result:");
  console.log(`  Usable now: ${usable.length}`);
  if (usable.length)
    console.log(`    ${usable.map((r) => r.model).join(", ")}`);

  console.log(`  Missing/invalid: ${missing.length}`);
  if (missing.length)
    console.log(`    ${missing.map((r) => r.model).join(", ")}`);

  console.log(`  Blocked/errors: ${blocked.length}`);
  if (blocked.length)
    console.log(
      `    ${blocked.map((r) => `${r.model}(${r.state})`).join(", ")}`,
    );
}

async function main() {
  const args = parseArgs(process.argv.slice(2));
  if (args.help) return usage();
  if (!args.key) {
    usage();
    console.error(
      "Error: missing API key. Pass --key or set OPENROUTER_API_KEY.",
    );
    process.exit(2);
  }

  const models = await loadModels(args);
  if (!models.length) {
    console.error("Error: no models to probe.");
    process.exit(2);
  }

  console.log(
    `Probing ${models.length} model(s) against ${normalize(args.baseUrl)} ...`,
  );
  console.log(`Delay between requests: ${args.delayMs}ms\n`);
  const results = [];
  for (let i = 0; i < models.length; i++) {
    const model = models[i];
    const r = await probeOne({
      model,
      key: args.key,
      baseUrl: args.baseUrl,
      timeoutMs: args.timeoutMs,
    });
    results.push(r);
    if (i < models.length - 1 && args.delayMs > 0) {
      await sleep(args.delayMs);
    }
  }

  printTable(results);
  printBuckets(results);
  printSummary(results);

  const hasAvailable = results.some((r) => r.state === "available");
  process.exit(hasAvailable ? 0 : 1);
}

await main();
