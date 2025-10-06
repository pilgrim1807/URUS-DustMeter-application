import { MessageType } from '@protobuf-ts/runtime';
import { RpcError, RpcOptions } from '@protobuf-ts/runtime-rpc';
import type { Result } from 'oxide.ts';

export type GRPCRequest = {
  messageData: any;
  readonly message: MessageType<GRPCRequest['messageData']>;
  options?: RpcOptions;
};

export type GRPCResponse<R extends any = any, T extends (...args: any[]) => Promise<R> = (...args: any[]) => Promise<R>> = Result<
  any,
  { error: RpcError; calledFunction: T; dispatch: (r: R) => Promise<void> }
>;

export type GRPCMiddleware = {
  request: GRPCRequest;
  response?: GRPCResponse;
};
