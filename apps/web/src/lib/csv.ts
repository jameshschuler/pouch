export function toCsv(rows: string[][]): string {
	return rows.map((row) => row.map(csvField).join(",")).join("\r\n");
}

// Spreadsheet apps run cells starting with these as formulas, so exports prefix them with an apostrophe.
const formulaStart = /^[=+\-@\t\r]/;

function csvField(raw: string): string {
	const value = formulaStart.test(raw) ? `'${raw}` : raw;
	return /[",\r\n]/.test(value) ? `"${value.replaceAll('"', '""')}"` : value;
}

export function unescapeFormula(value: string): string {
	return value.startsWith("'") && formulaStart.test(value.slice(1))
		? value.slice(1)
		: value;
}

export function parseCsv(text: string): string[][] {
	const rows: string[][] = [];
	let row: string[] = [];
	let field = "";
	let quoted = false;

	for (let i = 0; i < text.length; i++) {
		const char = text[i];
		if (quoted) {
			if (char === '"' && text[i + 1] === '"') {
				field += '"';
				i++;
			} else if (char === '"') {
				quoted = false;
			} else {
				field += char;
			}
		} else if (char === '"') {
			quoted = true;
		} else if (char === ",") {
			row.push(field);
			field = "";
		} else if (char === "\n" || char === "\r") {
			if (char === "\r" && text[i + 1] === "\n") {
				i++;
			}
			row.push(field);
			rows.push(row);
			row = [];
			field = "";
		} else {
			field += char;
		}
	}
	if (field !== "" || row.length > 0) {
		row.push(field);
		rows.push(row);
	}
	return rows.filter((r) => r.some((value) => value.trim() !== ""));
}
