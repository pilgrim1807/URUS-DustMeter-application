import { RawAxiosRequestHeaders } from 'axios';
import { GenericError } from '@common/typescript/transport/errors';
import { Result } from 'oxide.ts';
import { HTTPClientResponse } from '@common/typescript/transport/http/HTTPClient';

interface MiddlewareError<R extends any = any, T extends (...args: any[]) => Promise<R> = (...args: any[]) => Promise<R>> {
  error: GenericError;
  calledFunction: T;
  dispatch: (r: R) => Promise<void>;
}

export type HTTPMiddlewareResponse = Result<HTTPClientResponse<any>, MiddlewareError>;

export interface HTTPMiddleware {
  request: {
    payload?: string | object | FormData;
    params?: Record<string, unknown>;
    headers?: RawAxiosRequestHeaders;
  };
  response?: HTTPMiddlewareResponse;
}
