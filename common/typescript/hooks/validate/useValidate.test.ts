import 'reflect-metadata';
import { Type } from 'class-transformer';
import { IsDefined, IsNotEmpty, IsNotEmptyObject, IsNumber, IsObject, IsPositive, IsString, MaxLength, ValidateNested } from 'class-validator';
import { useValidate } from './useValidate';

describe('Use validate hook test', () => {
  class TestValidation {
    @IsNotEmpty()
    @IsString()
    @MaxLength(10)
    public testString!: string;

    @IsNumber()
    @IsPositive()
    public testPositiveNumber!: number;
  }

  class TestNested {
    @IsDefined()
    @IsNotEmptyObject()
    @IsObject()
    @ValidateNested()
    @Type(() => TestValidation)
    public nested!: TestValidation;
  }

  it('validate test & callback', async () => {
    const cbTest = jest.fn();

    const { validate } = useValidate(TestValidation, cbTest);
    const testType = await validate({testString: 123, testPositiveNumber: 'string'});

    expect(Object.keys(testType)).toEqual(['testString', 'testPositiveNumber']);
    expect(cbTest).toBeCalledTimes(1);
  });

  it('validate nested', async () => {
    const cbTest = jest.fn();

    const { validate } = useValidate(TestNested, cbTest);
    const testType = await validate({
      nested: {
        testString: 123, testPositiveNumber: 'string',
      }
    });

    expect(Object.keys(testType)).toEqual(['nested']);
    expect(Object.keys(testType.nested!)).toEqual(['testString', 'testPositiveNumber']);
    expect(cbTest).toBeCalledTimes(1);
  });
});
