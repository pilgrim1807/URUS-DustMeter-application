import isObject from "./isObject";

describe('iObject', () => {
  it('test for all data types', () => {
    //objects
    expect(isObject({})).toBe(true);
    expect(isObject({test: 1234})).toBe(true);
    expect(isObject(Object.create(null))).toBe(true);

    //arrays
    expect(isObject([])).toBe(false);
    expect(isObject([123, {test: 123}])).toBe(false);

    //strings
    expect(isObject('')).toBe(false);
    expect(isObject('superString')).toBe(false);

    //class
    class Test {
      public test() {}
    }
    expect(isObject(Test)).toBe(false);

    //instance class
    expect(isObject(new Test())).toBe(false);

    //symbol
    expect(isObject(Symbol())).toBe(false);

    //Map & Set
    expect(isObject(new Set())).toBe(false);
    expect(isObject(new Map())).toBe(false);

    //null, boolean, undefined
    expect(isObject(null)).toBe(false);
    expect(isObject(true)).toBe(false);
    expect(isObject(false)).toBe(false);
    expect(isObject(undefined)).toBe(false);

    //numbers
    expect(isObject(10.15)).toBe(false);
    expect(isObject(NaN)).toBe(false);
    expect(isObject(Infinity)).toBe(false);

    //function
    expect(isObject(function () {})).toBe(false);
    expect(isObject(() => {})).toBe(false);
  });
});
