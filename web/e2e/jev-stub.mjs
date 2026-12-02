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
		}
		const labels = Object.keys(parsed.questions?.category?.criteria ?? {}).sort();
		const note = String(parsed.state ?? '').toLowerCase();
		const hit = labels.find((l) => note.includes(l.replace(/ \([A-Z]{3}\)$/, '').toLowerCase()));
		res.writeHead(200, { 'Content-Type': 'application/json' });
		res.end(JSON.stringify({ answers: { category: { choice: hit ?? '' } } }));
	});
}).listen(port, '127.0.0.1');
