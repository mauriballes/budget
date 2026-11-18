// Stands in for TypeSafe System One during e2e runs (the Go app's JEV_BASE_URL).
// Deterministic: picks the first category (by label) whose name appears in the
// note, else no choice (the app then stores no suggestion). Same request/response shape as internal/jev.
// Usage: node e2e/jev-stub.mjs <port>
import { createServer } from 'node:http';

const port = Number(process.argv[2] ?? 8191);

createServer((req, res) => {
	let body = '';
	req.on('data', (c) => (body += c));
	req.on('end', () => {
		let parsed = {};
		try {
			parsed = JSON.parse(body || '{}');
		} catch {
			// health checks send no JSON
		}
		const labels = Object.keys(parsed.questions?.category?.criteria ?? {}).sort();
		const note = String(parsed.state ?? '').toLowerCase();
		const hit = labels.find((l) => note.includes(l.replace(/ \([A-Z]{3}\)$/, '').toLowerCase()));
		res.writeHead(200, { 'Content-Type': 'application/json' });
		res.end(JSON.stringify({ answers: { category: { choice: hit ?? '' } } }));
	});
}).listen(port, '127.0.0.1');
