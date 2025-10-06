import { MessageType } from '@protobuf-ts/runtime';
import { RpcError, RpcMetadata, RpcOptions, ServerStreamingCall } from '@protobuf-ts/runtime-rpc';
import { Err, Ok } from 'oxide.ts';
import { MiddlewareDispatcher } from '@common/typescript/helpers/middleware';
import { GenericError } from '../errors';
import { ApiResult, GenericResult } from '../types';
import { ApiErrors, ErrorCode } from './errors';
import { GRPCMiddleware, GRPCResponse } from './middleware/types';

export type ExtractReturnType<T> = T extends (...args: any[]) => any
  ? ReturnType<T> extends PromiseLike<infer Return>
    ? Return
    : never
  : never;

export type ExtractFunctions<T> = {
  [key in keyof T]: T[key] extends (...args: any[]) => any ? T[key] : never;
};

export interface GRPCClientI<T extends object> {
  service: T;

  mapError(err: RpcError): GenericError;

  callPromise<DATA extends object, METHOD extends ExtractFunctions<T>[keyof ExtractFunctions<T>]>(params: {
    method: METHOD;
    message: MessageType<DATA>;
    messageData: DATA;
    options?: RpcOptions;
  }): Promise<ExtractReturnType<METHOD>>;

  call<DATA extends object, METHOD extends ExtractFunctions<T>[keyof ExtractFunctions<T>], RESULT>(
    params: {
      method: METHOD;
      message: MessageType<DATA>;
      messageData: DATA;
      options?: RpcOptions;
    },
    onSuccess: (response: ExtractReturnType<METHOD>) => RESULT
  ): ApiResult<RESULT>;

  //TODO: set more strict types
  callStream<
    DATA extends object,
    METHOD extends ExtractFunctions<T>[keyof ExtractFunctions<T>],
    RESULT,
    REQ extends object,
    RES extends object
  >(
    params: {
      method: METHOD;
      message: MessageType<DATA>;
      messageData: DATA;
      options?: RpcOptions;
    },
    onComplete: (data: REQ[]) => RESULT,
    onHeaders?: (headers: RpcMetadata) => void
  ): ApiResult<RESULT>;

  callStreamCallback<
    DATA extends object,
    METHOD extends ExtractFunctions<T>[keyof ExtractFunctions<T>],
    REQ extends object,
    RES extends object
  >(
    params: {
      method: METHOD;
      message: MessageType<DATA>;
      messageData: DATA;
      options?: RpcOptions;
    },
    onData: (data: REQ) => void,
    onComplete: () => void,
    onError: (error: Error) => void,
    onHeaders?: (headers: RpcMetadata) => void
  ): void;
}

export default class GRPCClient<T extends object> implements GRPCClientI<T> {
  constructor(public service: T, private dispatcher?: MiddlewareDispatcher<GRPCMiddleware>) {}

  public mapError(err: RpcError): GenericError {
    switch (err.code) {
      case ErrorCode.INVALID_ARGUMENT:
        return new ApiErrors.InvalidArgument(err.message);
      case ErrorCode.DEADLINE_EXCEEDED:
        return new ApiErrors.DeadlineExceeded(err.message);
      case ErrorCode.NOT_FOUND:
        return new ApiErrors.NotFound(err.message);
      case ErrorCode.PERMISSION_DENIED:
        return new ApiErrors.PermissionDenied(err.message);
      case ErrorCode.UNAUTHENTICATED:
        return new ApiErrors.Unauthenticated(err.message);
      case ErrorCode.UNIMPLEMENTED:
        return new ApiErrors.Unimplemented(err.message);
      default:
        return new ApiErrors.UnknownError(err.message);
    }
  }

  private getRpcErrorOrDefault(error?: any): RpcError {
    const message = typeof error?.message === 'string' ? error.message : 'Unknown error';
    return error instanceof RpcError ? error : new RpcError(message, ErrorCode.UNKNOWN);
  }

  private async dispatch(ctx: GRPCMiddleware) {
    if (this.dispatcher) {
      await this.dispatcher.dispatch(ctx);
    }
  }

  private mapResponse<S, E>(sm: (val: any) => S, em: (err: GenericError) => E, response?: GRPCResponse): S | E {
    if (response?.isOk()) {
      return sm(response.unwrap());
    }
    if (response?.isErr()) {
      return em(this.mapError(response.unwrapErr().error));
    }
    return em(this.getRpcErrorOrDefault());
  }

  private awaitStream = <REQ extends object, RES extends object, RESULT>(
    stream: ServerStreamingCall<RES, REQ>,
    onComplete: (data: REQ[]) => RESULT,
    onHeaders?: (headers: RpcMetadata) => void
  ): Promise<RESULT> => {
    return new Promise<RESULT>((resolve, reject) => {
      const data: REQ[] = [];
      stream.headers.then(onHeaders);
      stream.responses.onError((err) => reject(err));
      stream.responses.onMessage((d) => data.push(d));
      stream.responses.onComplete(() => resolve(onComplete(data)));
    });
  };

  public async callStream<
    DATA extends object,
    F extends ExtractFunctions<T>,
    METHOD extends F[keyof F],
    RESULT,
    REQ extends object,
    RES extends object
  >(
    params: {
      method: METHOD;
      message: MessageType<DATA>;
      messageData: DATA;
      options?: RpcOptions;
    },
    onComplete: (data: REQ[]) => RESULT,
    onHeaders?: (headers: RpcMetadata) => void
  ): ApiResult<RESULT> {
    const { method, options, message, messageData } = params;
    const ctx: GRPCMiddleware = { request: { messageData, message, options } };
    const createStream = () => {
      return method.call(this.service, message.create(ctx.request.messageData), ctx.request.options) as ServerStreamingCall<
        RES,
        REQ
      >;
    };

    return new Promise<GenericResult<RESULT>>(async (resolve) => {
      try {
        await this.dispatch(ctx);
        const result = await this.awaitStream(createStream(), onComplete, onHeaders);
        ctx.response = Ok(result);
        await this.dispatch(ctx);
        this.mapResponse(
          (val) => resolve(Ok(val)),
          (err) => {
            throw err;
          },
          ctx.response
        );
      } catch (e) {
        ctx.response = Err({
          error: this.getRpcErrorOrDefault(e),
          calledFunction: () => this.awaitStream(createStream(), onComplete, onHeaders),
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
          resolve(Err(e instanceof GenericError ? e : this.getRpcErrorOrDefault(e)));
        }
      }
    });
  }

  public callStreamCallback<
    DATA extends object,
    METHOD extends ExtractFunctions<T>[keyof ExtractFunctions<T>],
    REQ extends object,
    RES extends object
  >(
    params: {
      method: METHOD;
      message: MessageType<DATA>;
      messageData: DATA;
      options?: RpcOptions;
    },
    onData: (data: REQ) => void,
    onComplete: () => void,
    onError: (error: Error) => void,
    onHeaders?: (headers: RpcMetadata) => void
  ): void {
    const { method, options, message, messageData } = params;
    const ctx: GRPCMiddleware = { request: { messageData, message, options } };
    const createStream = () => {
      return method.call(this.service, message.create(ctx.request.messageData), ctx.request.options) as ServerStreamingCall<
        RES,
        REQ
      >;
    };

    (async () => {
      const onCompleteDispatch = async () => {
        onComplete();
        ctx.response = Ok('Stream completed');
        await this.dispatch(ctx);
      };

      const onDataDispatch = async (d: REQ) => {
        onData(d);
        ctx.response = Ok(d);
        await this.dispatch(ctx);
      };

      await this.dispatch(ctx);
      const stream = createStream();
      stream.headers.then(onHeaders);
      stream.responses.onError((err) => onError(err));
      stream.responses.onMessage((d) => onDataDispatch(d));
      stream.responses.onComplete(() => onCompleteDispatch());
    })();
  }

  public async callPromise<DATA extends object, F extends ExtractFunctions<T>, METHOD extends F[keyof F]>(params: {
    method: METHOD;
    message: MessageType<DATA>;
    messageData: DATA;
    options?: RpcOptions;
  }): Promise<ExtractReturnType<METHOD>> {
    const { method, options, messageData, message } = params;
    const ctx: GRPCMiddleware = { request: { messageData, message, options } };

    return new Promise(async (resolve, reject) => {
      try {
        await this.dispatch(ctx);
        const response = await method.call(this.service, message.create(ctx.request.messageData), ctx.request.options);
        ctx.response = Ok(response);
        await this.dispatch(ctx);
        this.mapResponse(resolve, reject, ctx.response);
      } catch (error) {
        ctx.response = Err({
          error: this.getRpcErrorOrDefault(error),
          calledFunction: () => method.call(this.service, message.create(ctx.request.messageData), ctx.request.options),
          dispatch: this.dispatch.bind(this),
        });
        try {
          await this.dispatch(ctx);
          this.mapResponse(resolve, reject, ctx.response);
        } catch (e) {}
        reject();
      }
    });
  }

  public async call<DATA extends object, F extends ExtractFunctions<T>, METHOD extends F[keyof F], RESULT>(
    params: {
      method: METHOD;
      message: MessageType<DATA>;
      messageData: DATA;
      options?: RpcOptions;
    },
    onSuccess: (response: ExtractReturnType<METHOD>) => RESULT
  ): ApiResult<RESULT> {
    try {
      const res = await this.callPromise<DATA, F, METHOD>(params);
      return Ok(onSuccess(res));
    } catch (e) {
      return Err(e instanceof GenericError ? e : this.getRpcErrorOrDefault(e));
    }
  }
}
