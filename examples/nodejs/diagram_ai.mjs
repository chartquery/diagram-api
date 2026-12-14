// AI Diagram API – Node.js example (Node 18+, ES module)
// Usage: CHARTQUERY_API_KEY=your-key node diagram_ai.mjs
import { writeFile } from "node:fs/promises";

const headers = { "x-api-key": process.env.CHARTQUERY_API_KEY, "Content-Type": "application/json" };

const response = await fetch("https://api.chartquery.com/v1/diagram/ai", {
  method: "POST",
  headers,
  body: JSON.stringify({
  "output_format": "svg",
  "prompt": "A flowchart of a CI/CD pipeline: push to git, lint, unit tests, build docker image, push to registry, deploy to staging, run e2e tests, deploy to production"
}),
});
if (!response.ok) {
  console.error(`HTTP ${response.status}: ${await response.text()}`);
  process.exit(1);
}

await writeFile("ai-diagram.png", Buffer.from(await response.arrayBuffer()));
console.log("Saved ai-diagram.png");
