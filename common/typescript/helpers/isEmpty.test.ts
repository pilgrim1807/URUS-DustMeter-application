import { isEmpty } from './isEmpty';

describe('isEmpty', () => {
  it('should correct behavior', () => {
    expect(isEmpty(undefined)).toBe(true);
    expect(isEmpty(null)).toBe(true);
    expect(isEmpty('')).toBe(true);
    expect(isEmpty([])).toBe(true);
    expect(isEmpty({})).toBe(true);
    expect(isEmpty(NaN)).toBe(true);

    expect(isEmpty(0)).toBe(false);
    expect(isEmpty(1)).toBe(false);
    expect(isEmpty('a')).toBe(false);
    expect(isEmpty(['a'])).toBe(false);
    expect(isEmpty({ a: 1 })).toBe(false);
  });
});
