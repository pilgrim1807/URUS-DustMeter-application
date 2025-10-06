import assert from 'assert';
import path from 'path';
import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import deepmerge from '../helpers/deepmerge';

export { status as GRPCStatus, Metadata as GRPCMetadata } from '@grpc/grpc-js';
export enum GRPCRequestType {
    DUPLEX_STREAM = 'bidi',
    SERVER_STREAM = 'serverStream',
    CLIENT_STREAM = 'clientStream',
    UNARY = 'unary',
}

type GRPCStatus = grpc.status;
type GRPCServerOptions = {
    protoPaths: string[];
};

export type GRPCCallMap = {
    [GRPCRequestType.DUPLEX_STREAM]: grpc.ServerDuplexStream<unknown, unknown>;
    [GRPCRequestType.SERVER_STREAM]: grpc.ServerWritableStream<unknown, unknown>;
    [GRPCRequestType.CLIENT_STREAM]: grpc.ServerReadableStream<unknown, unknown>;
    [GRPCRequestType.UNARY]: grpc.ServerUnaryCall<unknown, unknown>;
};

type ProtoMessage = object | Buffer | Uint8Array;

type GRPCResultOk = { result: 'ok'; message: ProtoMessage; metadata?: grpc.Metadata };
type GRPCResultErr = { result: 'err'; code: GRPCStatus, message?: string, metadata?: grpc.Metadata };
type GRPCResultEnd = { result: 'end'; code: GRPCStatus, metadata?: grpc.Metadata };
type GRPCResult = GRPCResultOk | GRPCResultErr | GRPCResultEnd;
type GRPCResponse = GRPCResult | Promise<GRPCResult | void> | void;

export type GRPCCallback<T extends GRPCRequestType> = (options: {
    metadata: grpc.Metadata;
    call: GRPCCallMap[T];
    sendCallback?: (r: GRPCResult) => void;
}) => GRPCResponse;

export type Callbacks = Record<string, {
    service: grpc.ServiceDefinition;
    methods: {
        [key: string]: {
            type: GRPCRequestType;
            caller: grpc.UntypedHandleCall;
        };
    };
}>;

const protoIncludeDirs = [
    path.resolve(path.join(process.cwd())),
];

export class GRPCServer {
    public services: grpc.GrpcObject = {};
    public server!: grpc.Server;
    public callbacks: Callbacks = {};

    constructor(options: GRPCServerOptions) {
        this.loadProtos(options.protoPaths);
        this.createServer();
    }

    public on<T extends GRPCRequestType, C extends GRPCCallMap[T]>(type: T, route: string, response: GRPCCallback<T>) {
        const [servicePath, method] = route.split('/');
        if (!servicePath || !method) {
            throw new Error(`Invalid route: ${route}`);
        }

        const serviceInstance = servicePath.split('.').reduce((o,i) => o[i] as grpc.GrpcObject, this.services);
        if (!serviceInstance.service) {
            throw new Error(`Invalid service: ${servicePath}`);
        }

        const service = (serviceInstance.service as unknown) as grpc.ServiceDefinition;
        const caller = ((call: C, callback?: grpc.sendUnaryData<object>) => {
            this.callerFactory(type)(response, call, callback);
        }) as grpc.UntypedHandleCall;

        if (this.callbacks[`${servicePath}`]) {
            this.callbacks[`${servicePath}`].methods[method] = { type, caller };
        } else {
            this.callbacks[`${servicePath}`] = {
                service,
                methods: {
                    [method]: { type, caller },
                }
            };
        }
    }

    public startServer(path: string): Promise<void> {
        this.useServices();

        return new Promise((resolve) => {
            this.server.bindAsync(
                path,
                grpc.ServerCredentials.createInsecure(), (err) => {
                    assert.ifError(err);
                    this.server.start();
                    resolve();
                },
            );
        });
    }

    public Ok(message: ProtoMessage, metadata?: grpc.Metadata): GRPCResultOk {
        return {
            result: 'ok',
            message,
            metadata,
        };
    }

    public Err(code: GRPCStatus, message?: string, metadata?: grpc.Metadata): GRPCResultErr {
        return {
            result: 'err',
            code,
            message,
            metadata,
        };
    }

    public End(code: GRPCStatus, metadata?: grpc.Metadata): GRPCResultEnd {
        return {
            result: 'end',
            code,
            metadata,
        };
    }

    public createServer() {
        this.server = new grpc.Server();
    }

    public loadProtos(protoPaths: string[]) {
        for (const protoPath of protoPaths) {
            const packageDefinition = protoLoader.loadSync(
                path.resolve(protoPath),
                {
                    keepCase: false,
                    longs: String,
                    enums: String,
                    defaults: true,
                    oneofs: true,
                    includeDirs: protoIncludeDirs,
                },
            );
            const protoDescriptor = grpc.loadPackageDefinition(packageDefinition);
            this.services = deepmerge(this.services, protoDescriptor);
        }
    }

    public useServices() {
        Object.values(this.callbacks).forEach((callback) => {
            const service = callback.service;
            if (!callback.methods) return;

            for (const methodName in callback.methods) {
                const method = callback.methods[methodName];
                if (!service[methodName]) {
                    continue;
                }

                this.server.register(
                    service[methodName].path, // path to grpc method
                    method.caller, // method
                    (data) => { // serializer
                        if (data instanceof Buffer) {
                            return data;
                        }
                        if (data instanceof Uint8Array) {
                            return Buffer.from(data);
                        }
                        return service[methodName].responseSerialize(data);
                    },
                    (data) => service[methodName].requestDeserialize(data), // deserializer
                    method.type, // request type
                )
            }
        });
    }

    public callerFactory<T extends GRPCRequestType>(type: T) {
        return (
            response: GRPCCallback<T>,
            call: GRPCCallMap[T],
            callback?: grpc.sendUnaryData<object>,
        ) => {
            switch (type) {
                case GRPCRequestType.UNARY:
                    return this.doUnaryCall<T>(response, call as GRPCCallMap[T], callback as grpc.sendUnaryData<object>);
                case GRPCRequestType.DUPLEX_STREAM:
                    return this.doStreamCall<T>(response, call as GRPCCallMap[T]);
                case GRPCRequestType.SERVER_STREAM:
                    return this.doStreamCall<T>(response, call as GRPCCallMap[T]);
                case GRPCRequestType.CLIENT_STREAM:
                    return this.doClientStreamCall<T>(response, call as GRPCCallMap[T], callback as grpc.sendUnaryData<object>);
            }
        }
    }

    public doUnaryCall<T extends GRPCRequestType>(
        response: GRPCCallback<T>,
        call: GRPCCallMap[T],
        callback: grpc.sendUnaryData<object>,
    ) {
        const sendCallback = (resp: GRPCResult) => this.doCallback(resp!, callback);
        const doResponse = Promise.resolve(response({
            metadata: call.metadata, call, sendCallback,
        }));
        doResponse.then((resp) => sendCallback(resp!));
    }

    public doStreamCall<T extends GRPCRequestType>(
        response: GRPCCallback<T>,
        call: GRPCCallMap[T],
    ) {
        Promise.resolve(response({
            metadata: call.metadata, call,
        }));
    }

    public doClientStreamCall<T extends GRPCRequestType>(
        response: GRPCCallback<T>,
        call: GRPCCallMap[T],
        callback: grpc.sendUnaryData<object>,
    ) {
        const sendCallback = (resp: GRPCResult) => this.doCallback(resp!, callback);
        const doResponse = Promise.resolve(response({
            metadata: call.metadata, call, sendCallback,
        }));
        doResponse.then((resp) => sendCallback(resp!));
    }

    public doCallback(resp: GRPCResult | undefined, callback: grpc.sendUnaryData<object>): void {
        if (!resp) return callback(null, {});

        switch(resp.result) {
            case 'ok':
                return callback(null, resp.message, resp.metadata);
            case 'err':
                return callback({
                    code: resp.code,
                    message: resp.message,
                }, null, resp.metadata);
            case 'end':
                return callback(null, resp.metadata);
        }
    }

    public arrayToBuffer(arrayBuffer: ArrayBuffer): Buffer {
        const buf = Buffer.alloc(arrayBuffer.byteLength);
        const view = new Uint8Array(arrayBuffer);
        for (let i = 0; i < buf.length; ++i) {
            buf[i] = view[i];
        }
        return buf;
    }
}

export default GRPCServer;
