<?php
// AI Diagram API – PHP example (ext-curl)
// Usage: CHARTQUERY_API_KEY=your-key php diagram_ai.php

function call(string $method, string $url, ?string $body = null): string
{
    $ch = curl_init($url);
    $headers = ['x-api-key: ' . getenv('CHARTQUERY_API_KEY')];
    if ($body !== null) {
        $headers[] = 'Content-Type: application/json';
        curl_setopt($ch, CURLOPT_POSTFIELDS, $body);
    }
    curl_setopt_array($ch, [
        CURLOPT_CUSTOMREQUEST => $method,
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT => 120,
        CURLOPT_HTTPHEADER => $headers,
    ]);
    $res = curl_exec($ch);
    $status = curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);
    if ($status >= 400) {
        fwrite(STDERR, "HTTP $status: $res\n");
        exit(1);
    }
    return $res;
}

$response = call('POST', 'https://api.chartquery.com/v1/diagram/ai', '{"output_format": "svg", "prompt": "A flowchart of a CI/CD pipeline: push to git, lint, unit tests, build docker image, push to registry, deploy to staging, run e2e tests, deploy to production"}');

file_put_contents('ai-diagram.png', $response);
echo 'Saved ai-diagram.png', PHP_EOL;
