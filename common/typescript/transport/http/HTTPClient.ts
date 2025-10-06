import axios, {
  AxiosError,
  AxiosInstance,
  AxiosRequestConfig,
  AxiosResponse,
  AxiosResponseHeaders,
  RawAxiosRequestHeaders,
  RawAxiosResponseHeaders,
  ResponseType,
  HttpStatusCode
} from 'axios';
import { Err, Ok } from 'oxide.ts';
import { MiddlewareDispatcher } from '@common/typescript/helpers/middleware';
import { ApiResult } from '@common/typescript/transport/types';
import { GenericError } from '../errors';
import { ApiErrors } from './errors';
import { HTTPMiddleware, HTTPMiddlewareResponse } from './middleware/types';

export interface HTTPClientRequestConfig {
  payload?: string | object | FormData;
  params?: Record<string, unknown>;
  headers?: RawAxiosRequestHeaders;
  progress?: (percent: number, loaded?: number, total?: number) => void;
  responseType?: ResponseType;
}

export interface HTTPClientResponse<T> {
  data: T;
  status: number;
  statusText: string;
  headers: RawAxiosResponseHeaders | AxiosResponseHeaders;
}

export type HTTPClientRequestType = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export interface HTTPClientI {
  dispatcher?: MiddlewareDispatcher<HTTPMiddleware>;

  call<T>(method: HTTPClientRequestType, url: string, config: HTTPClientRequestConfig): ApiResult<HTTPClientResponse<T>>;
}

export class HTTPClient implements HTTPClientI {
  private instance!: AxiosInstance;

  constructor(public host: string, public dispatcher?: MiddlewareDispatcher<HTTPMiddleware>) {
    this.instance = axios.create({
      baseURL: host,
    });
  }

  private async dispatch(ctx: HTTPMiddleware) {
    if (this.dispatcher) {
      await this.dispatcher.dispatch(ctx);
    }
  }

  private mapResponse<S, E>(sm: (val: any) => S, em: (err: GenericError) => E, response?: HTTPMiddlewareResponse): S | E {
    if (response?.isOk()) {
      return sm(response.unwrap());
    }
    if (response?.isErr()) {
      return em(response.unwrapErr().error);
    }
    return em(this.mapError(new AxiosError()));
  }

  public async call<T>(
    method: HTTPClientRequestType,
    url: string,
    config: HTTPClientRequestConfig
  ): ApiResult<HTTPClientResponse<T>> {
    const { payload, params, headers, progress, responseType } = config;
    const ctx: HTTPMiddleware = { request: { payload, params, headers } };
    return new Promise(async (resolve) => {
      try {
        await this.dispatch(ctx);
        const res = await this.instance.request<T>({
          method,
          url,
          ...this.mapToAxiosConfig({ ...ctx.request, responseType, progress }),
        });
        ctx.response = Ok(this.mapAxiosResponse<T>(res));
        await this.dispatch(ctx);
        this.mapResponse(
          (val) => resolve(Ok(val)),
          (err) => {
            throw err;
          },
          ctx.response
        );
      } catch (err: unknown) {
        ctx.response = Err({
          error: err instanceof AxiosError ? this.mapError(err) : this.mapError(new AxiosError()),
          calledFunction: async () => {
            const res = await this.instance.request<T>({
              method,
              url,
              ...this.mapToAxiosConfig({ ...ctx.request, responseType, progress }),
            });
            return this.mapAxiosResponse<T>(res);
          },
          dispatch: this.dispatch.bind(this),
        });
        try {
          await this.dispatch(ctx);
          this.mapResponse(
            (val) => resolve(Ok(val)),
            (err) => {
              throw err;
            },
            ctx.response
          );
        } catch (error) {
          resolve(Err(error instanceof GenericError ? error : this.mapError(new AxiosError())));
        }
      }
    });
  }

  private mapError(err: AxiosError<{ message: string }>): GenericError {
    const msg = err.response?.data?.message || err.message;
    if (!err.response) {
      return new ApiErrors.UnknownError(msg);
    }

    switch (err.code) {
      case 'ECONNABORTED':
        return new ApiErrors.TimeoutExceeded(msg);
    }

    switch (err.response.status) {
      case HttpStatusCode.UnprocessableEntity:
        return new ApiErrors.InvalidArgument(msg);
      case HttpStatusCode.RequestTimeout:
        return new ApiErrors.TimeoutExceeded(msg);
      case HttpStatusCode.GatewayTimeout:
        return new ApiErrors.TimeoutExceeded(msg);
      case HttpStatusCode.NotFound:
        return new ApiErrors.NotFound(msg);
      case HttpStatusCode.Conflict:
        return new ApiErrors.AlreadyExists(msg);
      case HttpStatusCode.Forbidden:
        return new ApiErrors.PermissionDenied(msg);
      case HttpStatusCode.Unauthorized:
        return new ApiErrors.Unauthenticated(msg);
      case HttpStatusCode.BadRequest:
        return new ApiErrors.BadRequest(msg);
      default:
        return new ApiErrors.UnknownError(msg);
    }
  }

  private mapAxiosResponse<T>(response: AxiosResponse<T>): HTTPClientResponse<T> {
    return {
      data: response.data,
      status: response.status,
      statusText: response.statusText,
      headers: response.headers,
    };
  }

  private mapToAxiosConfig(config: HTTPClientRequestConfig): AxiosRequestConfig {
    const onProgress = (progressEvt: any) => {
      if (config.progress) {
        const percent = Math.round((progressEvt.loaded * 100) / progressEvt.total);
        config.progress(percent, progressEvt.loaded, progressEvt.total);
      }
    };
    return {
      data: config.payload,
      params: config.params,
      headers: config.headers,
      responseType: config.responseType,
      onUploadProgress: onProgress,
      onDownloadProgress: onProgress,
    };
  }
}
