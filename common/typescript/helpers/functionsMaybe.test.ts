import { maybeInt, maybeArray, maybeString, maybeFloat, maybeBoolean } from './functionsMaybe';

describe('maybe functions', () => {
  it('should maybeInt has correct behavior', () => {
    expect(maybeInt('asd').isNone()).toBe(true);
    expect(maybeInt(undefined).isNone()).toBe(true);
    expect(maybeInt(null).isNone()).toBe(true);
    expect(maybeInt({}).isNone()).toBe(true);
    expect(maybeInt([]).isNone()).toBe(true);
    expect(maybeInt(() => void 0).isNone()).toBe(true);

    expect(maybeInt('1').isSome()).toBe(true);
    expect(maybeInt(1).isSome()).toBe(true);
  });

  it('should maybeString has correct behavior', () => {
    expect(maybeString('').isNone()).toBe(true);
    expect(maybeString(undefined).isNone()).toBe(true);
    expect(maybeString(null).isNone()).toBe(true);
    expect(maybeString({}).isNone()).toBe(true);
    expect(maybeString([]).isNone()).toBe(true);

    expect(maybeString({ a: 1 }).isSome()).toBe(true);
    expect(maybeString([1]).isSome()).toBe(true);
    expect(maybeString('string').isSome()).toBe(true);
    expect(maybeString(1).isSome()).toBe(true);
  });

  it('should maybeFloat has correct behavior', () => {
    expect(maybeFloat('dfd').isNone()).toBe(true);
    expect(maybeFloat(undefined).isNone()).toBe(true);
    expect(maybeFloat(null).isNone()).toBe(true);
    expect(maybeFloat({}).isNone()).toBe(true);
    expect(maybeFloat([]).isNone()).toBe(true);
    expect(maybeFloat(() => void 0).isNone()).toBe(true);

    expect(maybeFloat('1.2f').isSome()).toBe(true);
    expect(maybeFloat('1').isSome()).toBe(true);
    expect(maybeFloat(1.2).isSome()).toBe(true);
    expect(maybeFloat(1).isSome()).toBe(true);
  });

  it('should maybeBoolean has correct behavior', () => {
    expect(maybeBoolean('').isNone()).toBe(true);
    expect(maybeBoolean('T').isNone()).toBe(true);
    expect(maybeBoolean(undefined).isNone()).toBe(true);
    expect(maybeBoolean(null).isNone()).toBe(true);
    expect(maybeBoolean({}).isNone()).toBe(true);
    expect(maybeBoolean([]).isNone()).toBe(true);
    expect(maybeBoolean(() => void 0).isNone()).toBe(true);
    expect(maybeBoolean(10).isNone()).toBe(true);
    expect(maybeBoolean('10').isNone()).toBe(true);

    expect(maybeBoolean('true').isSome()).toBe(true);
    expect(maybeBoolean('false').isSome()).toBe(true);
    expect(maybeBoolean('1').isSome()).toBe(true);
    expect(maybeBoolean('0').isSome()).toBe(true);
    expect(maybeBoolean(1).isSome()).toBe(true);
    expect(maybeBoolean(0).isSome()).toBe(true);
    expect(maybeBoolean(true).isSome()).toBe(true);
    expect(maybeBoolean(false).isSome()).toBe(true);
  });

  it('should maybeArray has correct behavior', () => {
    expect(maybeArray('', maybeInt, ',').isNone()).toBe(true);
    expect(maybeArray('1,2,f,3', maybeInt, ',').isNone()).toBe(true);
    expect(maybeArray('1.2,2.1,2.1f,f', maybeFloat, ',').isNone()).toBe(true);
    expect(maybeArray('true,1,2,f', maybeBoolean, ',').isNone()).toBe(true);

    expect(maybeArray('1,2,3', maybeInt, ',').isSome()).toBe(true);
    expect(maybeArray('1.2,2.1', maybeFloat, ',').isSome()).toBe(true);
    expect(maybeArray('true,1,false', maybeBoolean, ',').isSome()).toBe(true);
  });
});
