import { describe, expect, it } from 'vitest';

import { dedupeLogLines, findLogMatches } from './logSearch';

const lines = [
  { number: 1, rawText: 'Planning infrastructure' },
  { number: 2, rawText: 'Plan: 2 to add' },
  { number: 3, rawText: 'error: boom' },
];

describe('findLogMatches', () => {
  it('matches plain text without treating punctuation as a pattern', () => {
    expect(findLogMatches(lines, 'plan:', false)).toEqual({ numbers: [2], invalid: false });
  });

  it('matches a regular expression and reports an invalid one', () => {
    expect(findLogMatches(lines, 'plan.*add', true)).toEqual({ numbers: [2], invalid: false });
    expect(findLogMatches(lines, '(', true)).toEqual({ numbers: [], invalid: true });
  });

  it('returns no matches for an empty query', () => {
    expect(findLogMatches(lines, '   ', false)).toEqual({ numbers: [], invalid: false });
  });
});

describe('dedupeLogLines', () => {
  it('keeps the latest row for a repeated line number', () => {
    expect(
      dedupeLogLines([
        { number: 2, rawText: 'first' },
        { number: 1, rawText: 'start' },
        { number: 2, rawText: 'second' },
      ]),
    ).toEqual([
      { number: 1, rawText: 'start' },
      { number: 2, rawText: 'second' },
    ]);
  });
});
