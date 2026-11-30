export interface SearchableLine {
  number: number;
  rawText?: string;
}

export interface LogMatchResult {
  numbers: number[];
  invalid: boolean;
}

/** Find log lines by plain text or a regular expression. The query is never written into the line HTML. */
export function findLogMatches(lines: SearchableLine[], query: string, asRegex: boolean): LogMatchResult {
  const needle = query.trim();
  if (needle === '') {
    return { numbers: [], invalid: false };
  }

  if (asRegex) {
    let expression: RegExp;
    try {
      expression = new RegExp(needle, 'i');
    } catch {
      return { numbers: [], invalid: true };
    }
    return {
      numbers: lines.filter((line) => expression.test(line.rawText ?? '')).map((line) => line.number),
      invalid: false,
    };
  }

  const lower = needle.toLowerCase();
  return {
    numbers: lines.filter((line) => (line.rawText ?? '').toLowerCase().includes(lower)).map((line) => line.number),
    invalid: false,
  };
}

/** Keep one row per line number. A repeated event replaces the previous row instead of adding a second one. */
export function dedupeLogLines<T extends { number: number }>(lines: T[]): T[] {
  const byNumber = new Map<number, T>();
  for (const line of lines) {
    byNumber.set(line.number, line);
  }
  return [...byNumber.values()].sort((left, right) => left.number - right.number);
}
