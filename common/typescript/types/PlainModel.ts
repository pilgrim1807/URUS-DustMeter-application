import { ClassConstructor, plainToClass } from 'class-transformer';

export const createPlainModel = <T>(cls: ClassConstructor<T>, object: T) => {
  return plainToClass(cls, object);
};

export default createPlainModel;
