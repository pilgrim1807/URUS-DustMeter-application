import GRPCServer, {Callbacks, GRPCCallback, GRPCCallMap, GRPCRequestType} from './index';
import path from 'path';
import * as protoLoader from "@grpc/proto-loader";
import * as grpc from "@grpc/grpc-js";
import deepmerge from "../helpers/deepmerge";

const proto1 = path.resolve(__dirname, 'proto', 'test1.proto');
const proto2 = path.resolve(__dirname, 'proto', 'test2.proto');

const protoIncludeDirs = [
  path.resolve(path.join(process.cwd())),
];

const paths = {
  GetConfiguration: 'urus.common.typescript.grpc_server.proto.ConfigurationService/GetConfiguration',
  GetReadings: 'urus.common.typescript.grpc_server.proto.ReadingsService/GetReadings',
};

describe('GRPC node js server', () => {
  it('constructor', () => {
    const loadProtos = jest.fn();
    const createServer = jest.fn();

    class MockedGRPC extends GRPCServer {
      loadProtos(protoPaths: string[]) {
        loadProtos(protoPaths);
      }

      createServer() {
        createServer()
      }
    }

    const options = {protoPaths: ['proto1.proto', 'proto2.proto']};
    new MockedGRPC(options);

    expect(createServer).toBeCalledTimes(1);
    expect(loadProtos).toBeCalledWith(options.protoPaths);
  });

  it('Load protos', () => {
    const createServer = jest.fn();

    class MockedGRPC extends GRPCServer {
      createServer() {
        createServer()
      }
    }

    const options = {protoPaths: [proto1, proto2]};
    const mockedGRPCServer = new MockedGRPC(options);

    let templateServices: grpc.GrpcObject = {};
    for (const protoPath of [proto1, proto2]) {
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
      templateServices = deepmerge(templateServices, protoDescriptor);
    }

    expect(JSON.stringify(mockedGRPCServer.services)).toEqual(JSON.stringify(templateServices));
  });

  it('Create server', () => {
    const grpcServer = new GRPCServer({protoPaths: [proto1, proto2]});

    expect(grpcServer.server).toBeInstanceOf(grpc.Server);
  });

  it('Grpc server On', () => {
    const grpcServer = new GRPCServer({protoPaths: [proto1, proto2]});
    const response = jest.fn();
    grpcServer.on(GRPCRequestType.UNARY, paths.GetConfiguration, response);

    grpcServer.on(GRPCRequestType.SERVER_STREAM, paths.GetReadings, response);

    grpcServer.on(GRPCRequestType.DUPLEX_STREAM, paths.GetReadings, response);

    grpcServer.on(GRPCRequestType.CLIENT_STREAM, paths.GetReadings, response);

    const callBacks: Callbacks = {};

    function updateCallbacks<T extends GRPCRequestType, C extends GRPCCallMap[T]>(type: T, route: string, response: GRPCCallback<T>, callbacks: Callbacks) {
      const [servicePath, method] = route.split('/');
      const serviceInstance = servicePath.split('.').reduce((o, i) => o[i] as grpc.GrpcObject, grpcServer.services);

      const service = (serviceInstance.service as unknown) as grpc.ServiceDefinition;
      const caller = ((call: C, callback?: grpc.sendUnaryData<object>) => {
        grpcServer.callerFactory(type)(response, call, callback);
      }) as grpc.UntypedHandleCall;

      if (callbacks[`${servicePath}`]) {
        callbacks[`${servicePath}`].methods[method] = {type, caller};
      } else {
        callbacks[`${servicePath}`] = {
          service,
          methods: {
            [method]: {type, caller},
          }
        };
      }
    }

    updateCallbacks(GRPCRequestType.UNARY, paths.GetConfiguration, response, callBacks);
    updateCallbacks(GRPCRequestType.SERVER_STREAM, paths.GetReadings, response, callBacks);
    updateCallbacks(GRPCRequestType.DUPLEX_STREAM, paths.GetReadings, response, callBacks);
    updateCallbacks(GRPCRequestType.CLIENT_STREAM, paths.GetReadings, response, callBacks);

    expect(JSON.stringify(grpcServer.callbacks)).toEqual(JSON.stringify(callBacks));
  });

  it('Start server', async () => {
    const useServices = jest.fn();

    class MockedGRPC extends GRPCServer {
      useServices() {
        useServices()
      }
    }

    const options = {protoPaths: [proto1, proto2]};

    const mockedGRPCServer = new MockedGRPC(options);

    const startServer = jest.fn();
    const bindAsync = jest.fn((path, cred, cb) => cb());
    mockedGRPCServer.server.start = startServer;
    mockedGRPCServer.server.bindAsync = bindAsync;

    await mockedGRPCServer.startServer('127.0.0.1:8080');
    expect(useServices).toBeCalledTimes(1);
    expect(startServer).toBeCalledTimes(1);
    expect(bindAsync).toBeCalledTimes(1);
    expect(bindAsync).toBeCalledWith('127.0.0.1:8080', grpc.ServerCredentials.createInsecure(), expect.any(Function));
  });

  it('Use services', () => {
    const options = {protoPaths: [proto1, proto2]};
    const response = jest.fn();
    const grpcServer = new GRPCServer(options);
    grpcServer.on(GRPCRequestType.UNARY, paths.GetConfiguration, response);

    grpcServer.on(GRPCRequestType.SERVER_STREAM, paths.GetReadings, response);

    grpcServer.on(GRPCRequestType.DUPLEX_STREAM, paths.GetReadings, response);

    grpcServer.on(GRPCRequestType.CLIENT_STREAM, paths.GetReadings, response);

    const register = jest.fn();

    grpcServer.server.register = register;

    grpcServer.useServices();

    const anyFunc = expect.any(Function);
    expect(register).nthCalledWith(1, '/' + paths.GetConfiguration, anyFunc, anyFunc, anyFunc, GRPCRequestType.UNARY);
    expect(register).nthCalledWith(2, '/' + paths.GetReadings, anyFunc, anyFunc, anyFunc, GRPCRequestType.CLIENT_STREAM);
    expect(register).toBeCalledTimes(2);
  });

  it('OK, Err, End', () => {
    const options = {protoPaths: [proto1, proto2]};
    const grpcServer = new GRPCServer(options);

    expect(grpcServer.Ok({test: 123}, new grpc.Metadata({waitForReady: true})))
      .toEqual({result: 'ok', message: {test: 123}, metadata: new grpc.Metadata({waitForReady: true})});

    expect(grpcServer.Err(grpc.status.NOT_FOUND, 'test error', new grpc.Metadata({cacheableRequest: true})))
      .toEqual({
        result: 'err',
        code: grpc.status.NOT_FOUND,
        message: 'test error',
        metadata: new grpc.Metadata({cacheableRequest: true})
      });

    expect(grpcServer.End(grpc.status.OK, new grpc.Metadata({corked: true})))
      .toEqual({result: 'end', code: grpc.status.OK, metadata: new grpc.Metadata({corked: true})});
  });

  it('Caller factory', () => {
    const options = {protoPaths: [proto1, proto2]};
    const doUnaryCall = jest.fn();
    const doStreamCall = jest.fn();
    const doClientStreamCall = jest.fn();

    class MockedGRPC extends GRPCServer {
      doUnaryCall<T extends GRPCRequestType>(response: GRPCCallback<T>, call: GRPCCallMap[T], callback: grpc.sendUnaryData<object>) {
        doUnaryCall(response, call, callback);
      }

      doStreamCall<T extends GRPCRequestType>(response: GRPCCallback<T>, call: GRPCCallMap[T]) {
        doStreamCall(response, call);
      }

      doClientStreamCall<T extends GRPCRequestType>(response: GRPCCallback<T>, call: GRPCCallMap[T], callback: grpc.sendUnaryData<object>) {
        doClientStreamCall(response, call, callback);
      }
    }

    const mockedGRPC = new MockedGRPC(options);

    // @ts-ignore
    mockedGRPC.callerFactory(GRPCRequestType.UNARY)(jest.fn(), jest.fn(), jest.fn());
    expect(doUnaryCall).toBeCalledTimes(1);
    expect(doUnaryCall).toBeCalledWith(expect.any(Function), expect.any(Function), expect.any(Function));

    // @ts-ignore
    mockedGRPC.callerFactory(GRPCRequestType.DUPLEX_STREAM)(jest.fn(), jest.fn());
    // @ts-ignore
    mockedGRPC.callerFactory(GRPCRequestType.DUPLEX_STREAM)(jest.fn(), jest.fn());
    expect(doStreamCall).toBeCalledTimes(2);
    expect(doStreamCall).nthCalledWith(1, expect.any(Function), expect.any(Function));
    expect(doStreamCall).nthCalledWith(2, expect.any(Function), expect.any(Function));

    // @ts-ignore
    mockedGRPC.callerFactory(GRPCRequestType.CLIENT_STREAM)(jest.fn(), jest.fn(), jest.fn());
    expect(doClientStreamCall).toBeCalledTimes(1);
    expect(doClientStreamCall).toBeCalledWith(expect.any(Function), expect.any(Function), expect.any(Function));
  });

  it('arrayToBuffer', () => {
    const options = {protoPaths: [proto1, proto2]};
    const grpcServer = new GRPCServer(options);

    const arrayBuffer = new Uint8Array([1, 2, 3]);
    const buffer = Buffer.alloc(arrayBuffer.byteLength);
    const view = new Uint8Array(arrayBuffer);
    for (let i = 0; i < buffer.length; ++i) {
      buffer[i] = view[i];
    }

    expect(grpcServer.arrayToBuffer(arrayBuffer)).toEqual(buffer);
  });
});
