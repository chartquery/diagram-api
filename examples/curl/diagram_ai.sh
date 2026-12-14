#!/usr/bin/env bash
# AI Diagram API – cURL example
# Usage: CHARTQUERY_API_KEY=your-key bash diagram_ai.sh
set -euo pipefail

curl -sS --fail-with-body -X POST "https://api.chartquery.com/v1/diagram/ai" \
  -H "x-api-key: ${CHARTQUERY_API_KEY}" \
  -H "Content-Type: application/json" \
  --data '{"output_format": "svg", "prompt": "A flowchart of a CI/CD pipeline: push to git, lint, unit tests, build docker image, push to registry, deploy to staging, run e2e tests, deploy to production"}' \
  -o ai-diagram.png

echo "Saved ai-diagram.png"
