import { Result } from 'oxide.ts';
import { GenericError } from './errors';

export type GenericResult<T> = Result<T, GenericError>;

export type ApiResult<T> = Promise<GenericResult<T>>;
