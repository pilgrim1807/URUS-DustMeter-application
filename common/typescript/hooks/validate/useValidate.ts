import { ClassConstructor, plainToClass } from 'class-transformer';
import { validate as validateDto, ValidationError } from 'class-validator';

export type NestedErrors<Values> = {
  [K in keyof Values]?: Values[K] extends any[]
    ? Values[K][number] extends object
      ? NestedErrors<Values[K][number]>[] | string | string[]
      : string | string[]
    : Values[K] extends object
    ? NestedErrors<Values[K]>
    : string;
};

type NestedObject<T> = {
  [K in keyof T]?: T[K] extends object
    ? NestedObject<T[K]>
    : any;
};

function convertErrorToNestedObject<T extends object, K extends keyof T>(
  errors: ValidationError[]
) {
  const result: {
    [K in keyof T]?: NestedErrors<T>;
  } = {};

  for (const error of Array.from(errors)) {
    if (error.constraints) {
      result[error.property as K] = Object.values(error.constraints) as NestedErrors<T>;
    } else if (error.children && error.children.length > 0) {
      result[error.property as K] = convertErrorToNestedObject(error.children) as NestedErrors<T>;
    }
  }

  return result;
}

export const useValidate = <T extends object, V extends NestedObject<T>>(
  ValidationClass: ClassConstructor<T>,
  cb?: () => void
) => {
  const validate = async (values: V): Promise<NestedErrors<T>> => {
    const dto = plainToClass(ValidationClass, values);
    const errors = await validateDto(dto);
    const errorObject = convertErrorToNestedObject(errors);
    cb && cb();
    return errorObject;
  };

  return { validate };
};
