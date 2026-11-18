// Money and month helpers. Amounts are integer minor units (centavos / cents);
// never convert through floats.

const TZ = 'America/La_Paz';

/** 123450 -> "1,234.50", with currency appended when given. */
export function formatMoney(minor: number, currency?: string | null): string {
	const sign = minor < 0 ? '-' : '';
	const abs = Math.abs(Math.trunc(minor));
	const whole = String(Math.floor(abs / 100)).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
	const cents = String(abs % 100).padStart(2, '0');
	return `${sign}${whole}.${cents}${currency ? ` ${currency}` : ''}`;
}

/** minor units -> plain editable text: 4050 -> "40.50". */
export function toInput(minor: number): string {
	return formatMoney(minor).replace(/,/g, '');
}

/**
 * Parses typed money into minor units, or null when it is not a clean amount.
 * Accepts "40", "40.5", "-12.30", "1,234.50", and "40,50" (comma as the decimal mark).
 */
export function parseMoney(text: string): number | null {
	let s = text.trim().replace(/\s/g, '');
	let sign = 1;
	if (s.startsWith('-') || s.startsWith('+')) {
		if (s[0] === '-') sign = -1;
		s = s.slice(1);
	}
	// A lone comma followed by 1-2 digits is a decimal comma ("40,50").
	if (!s.includes('.') && /^\d+,\d{1,2}$/.test(s)) s = s.replace(',', '.');
	if (!/^(\d{1,3}(,\d{3})+|\d+)(\.\d{1,2})?$/.test(s)) return null;
	const [whole, frac = ''] = s.replace(/,/g, '').split('.');
	const minor = Number(whole) * 100 + Number(frac.padEnd(2, '0'));
	return Number.isSafeInteger(minor) ? sign * minor || 0 : null;
}

function partsInLaPaz(d: Date) {
	const p = new Intl.DateTimeFormat('en-CA', { timeZone: TZ, year: 'numeric', month: '2-digit', day: '2-digit' })
		.formatToParts(d)
		.reduce<Record<string, string>>((acc, x) => ((acc[x.type] = x.value), acc), {});
	return { y: p.year, m: p.month, d: p.day };
}

/** Today as YYYY-MM-DD in La Paz. */
export function today(now = new Date()): string {
	const { y, m, d } = partsInLaPaz(now);
	return `${y}-${m}-${d}`;
}

/** Current month as YYYY-MM in La Paz. */
export function thisMonth(now = new Date()): string {
	return today(now).slice(0, 7);
}

export function shiftMonth(ym: string, delta: number): string {
	const [y, m] = ym.split('-').map(Number);
	const total = y * 12 + (m - 1) + delta;
	return `${Math.floor(total / 12)}-${String((total % 12) + 1).padStart(2, '0')}`;
}

export function monthLabel(ym: string): string {
	const [y, m] = ym.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1, 1)).toLocaleString('en', { month: 'long', year: 'numeric', timeZone: 'UTC' });
}
