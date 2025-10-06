import { None, Option, Some } from 'oxide.ts';
import { isEmpty } from './isEmpty';

const getSplittedArray = (val: string, splitter: string): string[] => {
  return val.split(splitter).filter((id) => id !== '');
};

export const maybeString = (val: any): Option<string> => {
  return isEmpty(val) ? None : Some(String(val));
};

export const maybeInt = (val: any): Option<number> => {
  const num = parseInt(val, 10);
  return isNaN(num) ? None : Some(num);
};

export const maybeDate = (val: any): Option<Date> => {
  const timestamp = parseInt(val, 10);
  if (isNaN(timestamp)) {
    return None;
  }
  const date = new Date(timestamp);
  return isNaN(date.getTime()) ? None : Some(date);
};

export const maybeFloat = (val: any): Option<number> => {
  const num = parseFloat(val);
  return isNaN(num) ? None : Some(num);
};

export const maybeBoolean = (val: any): Option<boolean> => {
  switch (val) {
    case 'true':
      return Some(true);
    case 'false':
      return Some(false);
    case true:
      return Some(true);
    case false:
      return Some(false);
    case '1':
      return Some(true);
    case '0':
      return Some(false);
    case 1:
      return Some(true);
    case 0:
      return Some(false);
  }

  return None;
};

export const maybeArray = <T>(val: any, mapper: (val: string) => Option<T>, splitter: string): Option<Array<T>> => {
  const arrayString = maybeString(val);
  if (arrayString.isNone()) {
    return None;
  }
  return Option.all(...getSplittedArray(arrayString.unwrap(), splitter).map((v) => mapper(v)));
};
