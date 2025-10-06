import deepmerge from "./deepmerge";

describe('deepmerge', () => {
  it('simple objects', () => {
    const obj1 = {
      string1: 'string1',
      number1: 123456
    };
    const obj2 = {
      string2: 'string2',
      number2: 1234567,
      array: []
    };
    const obj3 = {
      string1: 'string99',
      number2: 100
    };

    //concat & extends test
    expect(deepmerge(obj1, obj2)).toEqual(Object.assign({}, obj1, obj2));

    //overload test
    expect(deepmerge(obj1, obj2, obj3)).toEqual({
      string2: 'string2',
      number1: 123456,
      array: [],
      string1: 'string99',
      number2: 100,
    });
  });

  it('nested objects', () => {
    const obj1 = {
      nested1Obj1: {
        string1: 'string',
        number1: 123,
        nested1: {
          string1: 'string',
          number1: 12345
        }
      },
      nested2Obj1: {
        string1: 'string1',
        number1: 1234,
        nested1: {
          string1: 'string11',
          number1: 1234567
        }
      },
    };
    const obj2 = {
      nested1Obj2: {
        string1: 'string',
        number1: 123,
        nested1: {
          string1: 'string',
          number1: 12345
        }
      },
      nested2Obj2: {
        string1: 'string1',
        number1: 1234,
        nested1: {
          string1: 'string11',
          number1: 1234567
        }
      },
      nested3Obj2: {
        string1: 'string1',
        number1: 1234,
        nested1: {
          string1: 'string11',
          number1: 1234567
        }
      }
    };
    const obj3 = {
      nested1Obj1: {
        string1: 'overloadString',
        number1: 9999,
        nested1: {
          string1: 'overloadString',
          number1: 55555
        }
      },
      nested2Obj2: {
        string1: 'overloadString2',
        number1: 99999,
        nested1: {
          string1: 'overloadString2',
          number1: 666666
        }
      },
    };

    //concat & extends test
    expect(deepmerge(obj1, obj2)).toEqual(Object.assign({}, obj1, obj2));

    //overload test
    expect(deepmerge(obj1, obj2, obj3)).toEqual({
      nested2Obj1: {
        string1: 'string1',
        number1: 1234,
        nested1: {
          string1: 'string11',
          number1: 1234567
        }
      },
      nested1Obj2: {
        string1: 'string',
        number1: 123,
        nested1: {
          string1: 'string',
          number1: 12345
        }
      },
      nested3Obj2: {
        string1: 'string1',
        number1: 1234,
        nested1: {
          string1: 'string11',
          number1: 1234567
        }
      },
      nested1Obj1: {
        string1: 'overloadString',
        number1: 9999,
        nested1: {
          string1: 'overloadString',
          number1: 55555
        }
      },
      nested2Obj2: {
        string1: 'overloadString2',
        number1: 99999,
        nested1: {
          string1: 'overloadString2',
          number1: 666666
        }
      },
    });
  });

  it('simple arrays', () => {
    const arr1 = [1, 2, 3, 4, 5, 'str1', 'str2', 'str999'];
    const arr2 = [6, 7, 8, 9, 10, 'str3', 'str4'];

    //repeated indexes in first array should be replaced to second array
    expect(deepmerge(arr1, arr2)).toEqual({
      '0': 6,
      '1': 7,
      '2': 8,
      '3': 9,
      '4': 10,
      '5': 'str3',
      '6': 'str4',
      '7': 'str999',
    });
  });

  it('nested arrays', () => {
    const arr1 = [[1, 2, 3], [4, 5, 6], [7, 8, 9]];
    const arr2 = [[6, 7, 8], [4, 5, 7, 9, 10, 0]];

    //in nested arrays values should be extended. Same values must occur once
    expect(deepmerge(arr1, arr2)).toEqual({
      '0': [1, 2, 3, 6, 7, 8],
      '1': [4, 5, 6, 7, 9, 10, 0],
      '2': [7, 8, 9]
    });
  });

  it('mixed arrays & objects', () => {
    const arr1 = [{number1: 1, string1: 'string1', obj1: {number1: 1, string1: 'string1'}}];
    const arr2 = [{number2: 2, string2: 'string2', obj2: {number2: 2, string2: 'string2'}}];

    const arr3 = [{number1: 3, string2: 'string3', obj1: {number1: 3, string3: 'string3'}}, 3];

    //extends & concat nested objects tests
    expect(deepmerge(arr1, arr2)).toEqual({
      '0': {
        number1: 1,
        string1: 'string1',
        obj1: {number1: 1, string1: 'string1'},
        number2: 2,
        string2: 'string2',
        obj2: {number2: 2, string2: 'string2'}
      }
    });

    //overload test
    expect(deepmerge(arr1, arr2, arr3)).toEqual({
      '0': {
        number1: 3,
        string1: 'string1',
        number2: 2,
        string2: 'string3',
        obj1: {number1: 3, string1: 'string1', string3: 'string3'},
        obj2: {number2: 2, string2: 'string2'}
      },
      '1': 3
    });
  });
});
