import { Ok, Err } from 'oxide.ts';
import { RpcError } from '@protobuf-ts/runtime-rpc';
import { ApiErrors, ErrorCode } from './errors';
import GRPCClient from './GRPCClient';
import * as proto from '@common/protobuf/test/proto/index';

describe('GRPC Client', () => {
  const mkRpcError = (code: string) => (new RpcError('', code, {}));

  const mkDispatcher = () => {
    const dispatchResponseUwrapped = jest.fn();
    const dispatch = jest.fn(({
      request,
      response,
    }) => response && dispatchResponseUwrapped(response.isOk() ? response.unwrap() : response.unwrapErr()));
    const dispatcher = {
      middlewares: [],
      dispatch,
      use: jest.fn(),
    };
    return { dispatcher, dispatchResponseUwrapped, dispatch };
  };

  it('map grpc errors to api errors', () => {
    const client = new GRPCClient({});

    const errors = [
      mkRpcError(ErrorCode.INVALID_ARGUMENT),
      mkRpcError(ErrorCode.DEADLINE_EXCEEDED),
      mkRpcError(ErrorCode.NOT_FOUND),
      mkRpcError(ErrorCode.PERMISSION_DENIED),
      mkRpcError(ErrorCode.UNAUTHENTICATED),
      mkRpcError(ErrorCode.UNIMPLEMENTED),
      mkRpcError(ErrorCode.UNAVAILABLE),
      mkRpcError(ErrorCode.UNKNOWN),
    ];

    const exp = [
      new ApiErrors.InvalidArgument(),
      new ApiErrors.DeadlineExceeded(),
      new ApiErrors.NotFound(),
      new ApiErrors.PermissionDenied(),
      new ApiErrors.Unauthenticated(),
      new ApiErrors.Unimplemented(),
      new ApiErrors.Unavailable(),
      new ApiErrors.UnknownError(),
    ];

    for (const i in errors) {
      expect(client.mapError(errors[i])).toEqual(exp[i]);
    }
  });

  it('map not defined grpc errors to UnknownError', () => {
    const client = new GRPCClient({});
    expect(client.mapError(mkRpcError('CANCELLED'))).toEqual(new ApiErrors.UnknownError());
    expect(client.mapError(mkRpcError('UNKNOWN'))).toEqual(new ApiErrors.UnknownError());
    expect(client.mapError(mkRpcError('ABORTED'))).toEqual(new ApiErrors.UnknownError());
    expect(client.mapError(mkRpcError('NOT_REAL_GRPC_ERROR'))).toEqual(new ApiErrors.UnknownError());
  });

  it('call grpc method, positive case', async () => {
    const dispatcher = mkDispatcher();
    const method = jest.fn(() => Promise.resolve({ response: 123 }));
    const client = new GRPCClient({ method }, dispatcher.dispatcher);
    const res = await client.call({
        method,
        message: proto.TestRequest,
        messageData: { id: 1 },
        options: { test: 'test' },
      },
      (response) => response,
    );
    expect(method).toBeCalledWith(proto.TestRequest.create({ id: 1 }), { test: 'test' });
    expect(res.unwrap()).toEqual({ response: 123 });
    expect(dispatcher.dispatch).toHaveBeenNthCalledWith(1, {
      request: { message: proto.TestRequest, messageData: { id: 1 }, options: { test: 'test' } },
      response: expect.any(Object),
    });
    expect(dispatcher.dispatchResponseUwrapped).toHaveBeenNthCalledWith(1, { response: 123 });
  });

  it('call grpc method, negative case', async () => {
    const dispatcher = mkDispatcher();
    const method = jest.fn(() => Promise.reject(new RpcError('error', ErrorCode.INVALID_ARGUMENT, {})));
    const client = new GRPCClient({ method }, dispatcher.dispatcher);
    const res = await client.call({
        method,
        message: proto.TestRequest,
        messageData: { id: 1 },
        options: { test: 'test' },
      },
      (response) => response,
    );
    expect(method).toBeCalledWith(proto.TestRequest.create({ id: 1 }), { test: 'test' });
    expect(res.unwrapErr().errorMessage).toEqual(new ApiErrors.InvalidArgument().errorMessage);
    expect(dispatcher.dispatch).toHaveBeenNthCalledWith(1, {
      request: { message: proto.TestRequest, messageData: { id: 1 }, options: { test: 'test' } },
      response: expect.any(Object),
    });
    expect(dispatcher.dispatchResponseUwrapped).toHaveBeenNthCalledWith(1, new RpcError('error', ErrorCode.INVALID_ARGUMENT, {}));
  });

  it('callPromise grpc method, positive case', async () => {
    const dispatcher = mkDispatcher();
    const method = jest.fn(() => Promise.resolve({ response: 123 }));
    const client = new GRPCClient({ method }, dispatcher.dispatcher);
    const res = await client.callPromise({
        method,
        message: proto.TestRequest,
        messageData: { id: 1 },
        options: { test: 'test' },
      },
    );
    expect(method).toBeCalledWith(proto.TestRequest.create({ id: 1 }), { test: 'test' });
    expect(res).toEqual({ response: 123 });
    expect(dispatcher.dispatch).toHaveBeenNthCalledWith(1, {
      request: { message: proto.TestRequest, messageData: { id: 1 }, options: { test: 'test' } },
      response: expect.any(Object),
    });
    expect(dispatcher.dispatchResponseUwrapped).toHaveBeenNthCalledWith(1, { response: 123 });
  });

  it('callPromise grpc method, negative case', async () => {
    const dispatcher = mkDispatcher();
    const method = jest.fn(() => Promise.reject(new RpcError('error', ErrorCode.INVALID_ARGUMENT, {})));
    const client = new GRPCClient({ method }, dispatcher.dispatcher);
    await expect(client.callPromise({
        method,
        message: proto.TestRequest,
        messageData: { id: 1 },
        options: { test: 'test' },
      },
    )).rejects.toEqual(new RpcError('error', ErrorCode.INVALID_ARGUMENT, {}));
    expect(method).toBeCalledWith(proto.TestRequest.create({ id: 1 }), { test: 'test' });
    expect(dispatcher.dispatch).toHaveBeenNthCalledWith(1, {
      request: { message: proto.TestRequest, messageData: { id: 1 }, options: { test: 'test' } },
      response: expect.any(Object),
    });
    expect(dispatcher.dispatchResponseUwrapped).toHaveBeenNthCalledWith(1, new RpcError('error', ErrorCode.INVALID_ARGUMENT, {}));
  });

  it('callStream grpc method, positive case', async () => {
    const dispatcher = mkDispatcher();
    const method = jest.fn();
    const client = new GRPCClient({ method }, dispatcher.dispatcher);
    const res = await client.callStream({
        method,
        message: proto.TestRequest,
        messageData: { id: 1 },
        options: { test: 'test' },
      },
      () => Promise.resolve(Ok({ response: 123 })),
    );
    expect(method).toBeCalledWith(proto.TestRequest.create({ id: 1 }), { test: 'test' });
    expect(res.unwrap()).toEqual({ response: 123 });
    expect(dispatcher.dispatch).toHaveBeenNthCalledWith(1, {
      request: { message: proto.TestRequest, messageData: { id: 1 }, options: { test: 'test' } },
    });
  });

  it('callStream grpc method, negative case', async () => {
    const dispatcher = mkDispatcher();
    const method = jest.fn();
    const client = new GRPCClient({ method }, dispatcher.dispatcher);
    const res = await client.callStream({
        method,
        message: proto.TestRequest,
        messageData: { id: 1 },
        options: { test: 'test' },
      },
      () => Promise.resolve(Err(new ApiErrors.InvalidArgument())),
    );
    expect(method).toBeCalledWith(proto.TestRequest.create({ id: 1 }), { test: 'test' });
    expect(res.unwrapErr().errorMessage).toEqual(new ApiErrors.InvalidArgument().errorMessage);
    expect(dispatcher.dispatch).toHaveBeenNthCalledWith(1, {
      request: { message: proto.TestRequest, messageData: { id: 1 }, options: { test: 'test' } },
    });
  });
});
