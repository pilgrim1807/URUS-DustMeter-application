import * as grpc from '@grpc/grpc-js';
import { RpcError } from '@protobuf-ts/runtime-rpc';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';

import {
    IExampleService,
    exampleServiceDefinition,
} from '@common/bazel/rules/ts_proto/test/proto/example.grpc-server';

import {
    ExampleServiceClient,
} from '@common/bazel/rules/ts_proto/test/proto/example.client';

import {
    UnaryCommonMessage,
    GetUnaryMessageRequest,
    GetUnaryMessageResponse,
    StreamCommonMessage,
    GetStreamMessageRequest,
    GetStreamMessageResponse,
} from '@common/bazel/rules/ts_proto/test/proto/example';

describe('protobuf-ts rule', () => {
    let server: grpc.Server;
    let grpcTransport: GrpcTransport;
    let client: ExampleServiceClient;

    beforeAll(async () => {
        const srv = await createServer();
        server = srv.server;
        grpcTransport = new GrpcTransport({
            host: srv.host,
            channelCredentials: grpc.ChannelCredentials.createInsecure(),
        });
        client = new ExampleServiceClient(grpcTransport);
    });

    afterAll(() => {
        server.forceShutdown();
    });

    it('positive case: send unary request and get response', async () => {
        const request = GetUnaryMessageRequest.create({
            ping: 'giveMePong',
        });
        const expResponse = GetUnaryMessageResponse.create({
            message: UnaryCommonMessage.create({
                value: 'pong',
            }),
        });

        const getMessage = new Promise(async (resolve) => {
            await client.getMessage(request).then(resolve, resolve);
        });

        expect(await getMessage).toEqual(
            expect.objectContaining({
                response: expResponse,
            }),
        );
    });

    it('negative case: send unary request and get error', async () => {
        const request = GetUnaryMessageRequest.create({
            ping: 'wrong argument',
        });

        const getMessage = new Promise(async (resolve) => {
            await client.getMessage(request).then(resolve, resolve);
        });

        expect(await getMessage).toEqual(
            new RpcError('Invalid argument', 'INVALID_ARGUMENT', {}),
        );
    });

    it('positive case: send stream request and get responses (await-style)', async () => {
        const request = GetStreamMessageRequest.create({
            ping: 'giveMePong',
            count: 5,
        });

        const expected = [];
        for (let i = 1; i <= 5; i++) {
            expected.push(GetStreamMessageResponse.create({
                message: StreamCommonMessage.create({
                    value: 'pong',
                    index: i,
                }),
            }));
        }

        const gotMessages = [];

        const stream = client.getMessageStream(request);
        for await (const message of stream.responses) {
            gotMessages.push(message);
        }
        let {status, trailers} = await stream;

        expect(gotMessages).toEqual(expected);
        expect(status.code).toEqual('OK');
        expect(trailers).toEqual({
            status: 'done',
        });
    });

    it('positive case: send stream request and get responses (callback-style)', async () => {
        const request = GetStreamMessageRequest.create({
            ping: 'giveMePong',
            count: 5,
        });

        const expected = [];
        for (let i = 1; i <= 5; i++) {
            expected.push(GetStreamMessageResponse.create({
                message: StreamCommonMessage.create({
                    value: 'pong',
                    index: i,
                }),
            }));
        }

        const gotMessages: GetStreamMessageResponse[] = [];
        const gotErrorCb = jest.fn();
        const onCompleteCb = jest.fn();

        const stream = client.getMessageStream(request);
        stream.responses.onMessage((response) => gotMessages.push(response));
        stream.responses.onError(() => gotErrorCb());
        stream.responses.onComplete(() => onCompleteCb());

        let {status, trailers} = await stream;

        expect(gotMessages).toEqual(expected);
        expect(gotErrorCb).toBeCalledTimes(0);
        expect(onCompleteCb).toBeCalledTimes(1);
        expect(status.code).toEqual('OK');
        expect(trailers).toEqual({
            status: 'done',
        });
    });

    it('negative case: send stream request and get error', async () => {
        const request = GetStreamMessageRequest.create({
            ping: 'wrong request',
            count: 5,
        });

        const gotMessages: GetStreamMessageResponse[] = [];
        const gotErrorCb = jest.fn();
        const onCompleteCb = jest.fn();

        const stream = client.getMessageStream(request);
        stream.responses.onMessage((response) => gotMessages.push(response));
        stream.responses.onError((e) => gotErrorCb(e));
        stream.responses.onComplete(() => onCompleteCb());

        // we should wait for stream before matching expectations
        try {
            await stream;
        } catch {}

        expect(gotMessages).toEqual([]);
        expect(gotErrorCb).toBeCalledTimes(1);
        expect(gotErrorCb).toBeCalledWith(
            new RpcError('Invalid argument', 'INVALID_ARGUMENT', {}),
        );
        expect(onCompleteCb).toBeCalledTimes(0);
    });
});

const createServer = (): Promise<{
    server: grpc.Server,
    host: string,
}> => {
    const exampleService: IExampleService = {
        getMessage: (call, callback) => {
            if (call.request.ping === 'giveMePong') {
                callback(null, {
                    message: { value: 'pong' },
                });
            } else {
                callback({
                    code: 3,
                    message: 'Invalid argument',
                });
            }
        },
        getMessageStream: (call) => {
            if (call.request.ping !== 'giveMePong') {
                call.emit('error', {
                    code: 3,
                    message: 'Invalid argument',
                });
                call.end();
                return;
            }

            for (let i = 1; i <= call.request.count; i++) {
                call.write({
                    message: {
                        value: 'pong',
                        index: i,
                    },
                });
            }

            const metadata = new grpc.Metadata();
            metadata.add('status', 'done');
            call.end(metadata);
        },
    };

    return new Promise((resolve, reject) => {
        const server = new grpc.Server();
        server.addService(exampleServiceDefinition, exampleService);
        server.bindAsync(
            '127.0.0.1:0',
            grpc.ServerCredentials.createInsecure(),
            (err: Error | null, port: number) => {
                if (err) {
                    console.error(`Server error: ${err.message}`);
                    reject(err);
                } else {
                    server.start();
                    resolve({
                        server,
                        host: `127.0.0.1:${port}`,
                    });
                }
            }
        );
    });
};
