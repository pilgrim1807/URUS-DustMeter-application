import { createPlainModel } from './PlainModel';

describe('Plain Model', () => {
  it('create class & object with values', () => {
    class TestClass {
      public stringField!: string;

      public numberField!: number;
    }

    const testPlain = createPlainModel(TestClass, {
      stringField: 'asd',
      numberField: 123
    });

    expect(testPlain.stringField).toBe('asd');
    expect(testPlain.numberField).toBe(123);
  });
});
