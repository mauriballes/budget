import { createServer } from 'node:http';

const port = Number(process.argv[2] ?? 8191);

function parse(body) {
	try {
		const parsed = JSON.parse(body);
		const criteria = parsed.questions?.category?.criteria;
		if (typeof parsed.state !== 'string' || !criteria || typeof criteria !== 'object') return null;
		return { note: parsed.state.toLowerCase(), labels: Object.keys(criteria).sort() };
	} catch {
		return null;
	}
}

createServer((req, res) => {
	if (req.method !== 'POST') {
		res.writeHead(200).end('ok');
		return;
	}
	let body = '';
	req.on('data', (c) => (body += c));
	req.on('end', () => {
		const request = parse(body);
		if (!request) {
			res.writeHead(400, { 'Content-Type': 'text/plain' }).end(`unexpected Jev request: ${body}`);
			return;
		}
		const hit = request.labels.find((l) => request.note.includes(l.replace(/ \([A-Z]{3}\)$/, '').toLowerCase()));
		res.writeHead(200, { 'Content-Type': 'application/json' });
		res.end(JSON.stringify({ answers: { category: { choice: hit ?? '' } } }));
	});
}).listen(port, '127.0.0.1');
