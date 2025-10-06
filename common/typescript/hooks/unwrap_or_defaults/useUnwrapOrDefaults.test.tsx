import React from 'react';
import { unwrapOrDefaults, OptinableObject } from './useUnwrapOrDefaults';
import { None, Some, Option } from 'oxide.ts';

describe('useUnwrapOrDefaults hook', () => {
  it('should return the default value if the value is None', async () => {
    const stringValue: Option<string> = None;
    const numberValue: Option<number> = None;
    const booleanValue: Option<boolean> = None;
    const objectValue: Option<object> = None;
    const arrayValue: Option<number[]> = None;
    const undefinedValue: Option<undefined> = None;
    const nullValue: Option<null> = None;

    const defaults = unwrapOrDefaults({
      string: stringValue,
      number: numberValue,
      boolean: booleanValue,
      object: objectValue,
      array: arrayValue,
      undefined: undefinedValue,
      null: nullValue,
    }, {
      string: 'defaultString',
      number: 1,
      boolean: true,
      object: { a: 1 },
      array: [1, 2, 3],
      undefined: undefined,
      null: null,
    });

    expect(defaults.string).toEqual('defaultString');
    expect(defaults.number).toEqual(1);
    expect(defaults.boolean).toEqual(true);
    expect(defaults.object).toEqual({ a: 1 });
    expect(defaults.array).toEqual([1, 2, 3]);
    expect(defaults.undefined).toEqual(undefined);
    expect(defaults.null).toEqual(null);
  });

  it('should return the unwrapped value if the value is not None', async () => {
    const stringValue: Option<string> = Some('string');
    const numberValue: Option<number> = Some(2);
    const booleanValue: Option<boolean> = Some(false);
    const objectValue: Option<object> = Some({ b: 2 });
    const arrayValue: Option<number[]> = Some([4, 5, 6]);
    const undefinedValue: Option<undefined> = Some(undefined);
    const nullValue: Option<null> = Some(null);

    const defaults = unwrapOrDefaults({
      string: stringValue,
      number: numberValue,
      boolean: booleanValue,
      object: objectValue,
      array: arrayValue,
      undefined: undefinedValue,
      null: nullValue,
    }, {
      string: 'defaultString',
      number: 1,
      boolean: true,
      object: { a: 1 },
      array: [1, 2, 3],
      undefined: undefined,
      null: null,
    });

    expect(defaults.string).toEqual('string');
    expect(defaults.number).toEqual(2);
    expect(defaults.boolean).toEqual(false);
    expect(defaults.object).toEqual({ b: 2 });
    expect(defaults.array).toEqual([4, 5, 6]);
    expect(defaults.undefined).toEqual(undefined);
    expect(defaults.null).toEqual(null);
  });

  it('should return default nested values if the value is None', async () => {
    const nestedObjectValue: OptinableObject<string> = { a: { b: None } };
    const nestedArrayValue: OptinableObject<string>[] = [{ a: { b: None } }, { c: { d: None } }];

    const defaults = unwrapOrDefaults({
      nestedObject: nestedObjectValue,
      nestedArray: nestedArrayValue,
    }, {
      nestedObject: { a: { b: 'defaultString' } },
      nestedArray: [{ a: { b: 'defaultString1' } }, { c: { d: 'defaultString2' } }],
    });

    expect(defaults.nestedObject.a.b).toEqual('defaultString');
    expect(defaults.nestedArray[0]?.a?.b).toEqual('defaultString1');
    expect(defaults.nestedArray[1]?.c?.d).toEqual('defaultString2');
  });

  it('should return the unwrapped nested values if the value is not None', async () => {
    const nestedObjectValue: OptinableObject<string> = { a: { b: Some('string') } };
    const nestedArrayValue: OptinableObject<string>[] = [{ a: { b: Some('string1') } }, { c: { d: Some('string2') } }];

    const defaults = unwrapOrDefaults({
      nestedObject: nestedObjectValue,
      nestedArray: nestedArrayValue,
    }, {
      nestedObject: { a: { b: 'defaultString' } },
      nestedArray: [{ a: { b: 'defaultString1' } }, { c: { d: 'defaultString2' } }],
    });

    expect(defaults.nestedObject.a.b).toEqual('string');
    expect(defaults.nestedArray[0]?.a?.b).toEqual('string1');
    expect(defaults.nestedArray[1]?.c?.d).toEqual('string2');
  });
});
