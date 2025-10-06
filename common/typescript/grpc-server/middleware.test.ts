import Middleware, {RequestHeaders, RequestType} from "./middleware";
import express from 'express';
import http2 from 'http2';

jest.mock('http2', () => {
  return {
    ...jest.requireActual('http2'),
    connect: () => ({
      destroyed: false, on: () => {
      }
    }),
  }
});

describe('middleware', () => {
  it('constructor', async () => {
    const createGrpcClient = jest.fn();

    class MockedMiddleware extends Middleware {
      createGrpcClient() {
        createGrpcClient();
      }
    }

    const middleware = new MockedMiddleware({path: 'http://127.0.0.1:8080', options: {maxReservedRemoteStreams: 10}});
    expect(createGrpcClient).toBeCalledTimes(1);
    expect(middleware.o).toEqual({
      path: 'http://127.0.0.1:8080',
      options: {
        maxReservedRemoteStreams: 10
      }
    })
  });

  it('Create grpc client', () => {
    const middleware = new Middleware({path: 'http://127.0.0.1:8080', options: {maxReservedRemoteStreams: 10}});

    expect(middleware.grpcClient).toEqual({destroyed: false, on: expect.any(Function)});
  });

  it('Get middleware', () => {
    const createGrpcClient = jest.fn();
    const callGRPC = jest.fn();
    const nextFn = jest.fn();

    class MockedMiddleware extends Middleware {
      createGrpcClient() {
        // @ts-ignore
        this.grpcClient = {destroyed: false};
        createGrpcClient();
      }

      callGRPC(type: RequestType, req: express.Request, res: express.Response): Promise<unknown> {
        callGRPC(type, req, res);
        return new Promise((res) => res);
      }
    }

    const middleware = new MockedMiddleware({path: 'http://127.0.0.1:8080', options: {maxReservedRemoteStreams: 10}});
    expect(createGrpcClient).toBeCalledTimes(1);

    const middlewareFn = middleware.getMiddleware();

    const req = express().request;
    const res = express().response;

    //with non grpc header content-type
    req.headers['content-type'] = 'application/json';
    middlewareFn(req, res, nextFn);
    expect(createGrpcClient).toBeCalledTimes(1);
    expect(nextFn).toBeCalledTimes(1);
    expect(callGRPC).toBeCalledTimes(0);

    //with grpc header content-type
    req.headers["content-type"] = 'application/grpc-web+proto';
    req.method = 'POST';
    middlewareFn(req, res, nextFn);
    expect(createGrpcClient).toBeCalledTimes(1);
    expect(nextFn).toBeCalledTimes(1);
    expect(callGRPC).toBeCalledTimes(1);
    expect(callGRPC).nthCalledWith(1, middleware.getRequestType(req), req, res);

    //with grpc client destroyed
    // @ts-ignore
    middleware.grpcClient.destroyed = true;
    middlewareFn(req, res, nextFn);
    expect(createGrpcClient).toBeCalledTimes(2);
  });

  it('Get request type', () => {
    const middleware = new Middleware({path: 'http://127.0.0.1:8080', options: {maxReservedRemoteStreams: 10}});

    const req = express().request;
    req.method = 'GET';
    req.headers["content-type"] = 'application/xml';

    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    //post
    req.method = 'POST';
    req.headers["content-type"] = 'application/json';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    req.headers["content-type"] = 'application/grpc-web+proto';
    expect(middleware.getRequestType(req)).toEqual(RequestType.GRPC_PROTO);

    req.headers["content-type"] = 'application/grpc-web-text';
    expect(middleware.getRequestType(req)).toEqual(RequestType.GRPC_TEXT);

    //!post
    req.headers["content-type"] = 'application/grpc-web+proto';

    req.method = 'PUT';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    req.method = 'PATCH';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    req.method = 'DELETE';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    req.headers["content-type"] = 'application/grpc-web-text';
    req.method = 'GET';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    req.method = 'UPDATE';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);

    req.method = 'OPTIONS';
    expect(middleware.getRequestType(req)).toEqual(RequestType.HTTP);
  });

  it('callGRPC', () => {
    const processUnary = jest.fn();
    const grpcClientRequest = jest.fn();
    const mockedCatch = jest.fn();
    const mockedSetHeader = jest.fn();
    const processUnaryPromise = new Promise((res, rej) => res);
    processUnaryPromise.catch = mockedCatch;

    class MockedMiddleware extends Middleware {
      createGrpcClient() {
        // @ts-ignore
        this.grpcClient = {destroyed: false, request: grpcClientRequest};
      }

      processUnary(type: RequestType, req: express.Request, res: express.Response, h2req: http2.ClientHttp2Stream): Promise<unknown> {
        processUnary(type, req, res, h2req);
        return processUnaryPromise;
      }
    }

    const middleware = new MockedMiddleware({path: 'http://127.0.0.1:8080'});

    const res = express().response;
    res.setHeader = mockedSetHeader;
    const req = Object.assign({}, express().request, {path: 'my.grpc.path'});

    middleware.callGRPC(RequestType.GRPC_PROTO, req, res);
    expect(mockedSetHeader).nthCalledWith(1, 'content-type', 'application/grpc-web+proto');
    expect(grpcClientRequest).toBeCalledWith({
      [http2.constants.HTTP2_HEADER_TE]: 'trailers',
      [http2.constants.HTTP2_HEADER_METHOD]: http2.constants.HTTP2_METHOD_POST,
      [http2.constants.HTTP2_HEADER_CONTENT_TYPE]: 'application/grpc',
      [http2.constants.HTTP2_HEADER_PATH]: 'my.grpc.path',
    });
    expect(processUnary).toBeCalledWith(RequestType.GRPC_PROTO, req, res, grpcClientRequest());

    middleware.callGRPC(RequestType.GRPC_TEXT, req, res);
    expect(mockedSetHeader).nthCalledWith(2, 'content-type', 'application/grpc-web-text');

    expect(mockedCatch).toBeCalled();
  });

  it('processUnary', () => {
    const headers: RequestHeaders = {
      [http2.constants.HTTP2_HEADER_STATUS]: 200,
      [http2.constants.HTTP2_HEADER_PATH]: 'mytestpath',
    };
    const mockedWriteGRPC = jest.fn();
    const mockedEndGRPC = jest.fn();
    const grpcClientRequestOn = jest.fn((evt, callback) => {
      if (evt === 'response') {
        callback(headers);
        return;
      }
      if (evt === 'data') {
        callback([123, 456]);
      }
      if (evt === 'end') {
        callback();
      }
    });
    const grpcClientRequest = {
      on: grpcClientRequestOn,
      write: mockedWriteGRPC,
      end: mockedEndGRPC
    };
    const expressReqOn = jest.fn((evt, callback) => {
      if (evt === 'data') {
        callback(['test', 123]);
      }
      if (evt === 'end') {
        callback();
      }
    });
    const mockedSetHeader = jest.fn();
    const mockedAddTrailers = jest.fn();
    const extractHeaders = jest.fn();
    const extractTrailingHeaders = jest.fn();
    const getTrailersPayload = jest.fn();

    const mockedWrite = jest.fn();
    const mockedEnd = jest.fn();
    const req = Object.assign({}, express().request, {path: 'my.grpc.path'});
    //@ts-ignore
    req.on = expressReqOn;
    const res = express().response;
    res.setHeader = mockedSetHeader;
    res.addTrailers = mockedAddTrailers;
    res.write = mockedWrite;
    res.end = mockedEnd;

    class MockedMiddleware extends Middleware {
      createGrpcClient() {}

      extractHeaders(headers: RequestHeaders): RequestHeaders {
        extractHeaders(headers);
        return headers;
      }

      extractTrailingHeaders(headers: RequestHeaders): RequestHeaders {
        extractTrailingHeaders(headers);
        return headers;
      }

      getTrailersPayload(headers: RequestHeaders): Buffer[] {
        getTrailersPayload(headers);
        return [Buffer.from(new Uint8Array([123, 456])), Buffer.from(new Uint8Array([789, 154]))];
      }
    }

    const middleware = new MockedMiddleware({path: 'http://127.0.0.1:8080'});

    //@ts-ignore
    middleware.processUnary(RequestType.GRPC_PROTO, req, res, grpcClientRequest);

    //correct call times & events (callback behavior is tested below)
    expect(grpcClientRequestOn).toBeCalledTimes(4);
    expect(grpcClientRequestOn).toBeCalledWith('response', expect.any(Function));
    expect(grpcClientRequestOn).toBeCalledWith('data', expect.any(Function));
    expect(grpcClientRequestOn).toBeCalledWith('end', expect.any(Function));
    expect(grpcClientRequestOn).toBeCalledWith('error', expect.any(Function));
    expect(expressReqOn).toBeCalledTimes(2);
    expect(expressReqOn).toBeCalledWith('data', expect.any(Function));
    expect(expressReqOn).toBeCalledWith('end', expect.any(Function));

    //correct callback behavior tests
    //grpcClientRequestOn, response
    expect(extractTrailingHeaders).nthCalledWith(1, headers);
    expect(extractHeaders).nthCalledWith(1, headers);
    expect(mockedSetHeader).nthCalledWith(1, http2.constants.HTTP2_HEADER_STATUS, 200);
    expect(mockedSetHeader).nthCalledWith(2, http2.constants.HTTP2_HEADER_PATH, 'mytestpath');
    expect(mockedAddTrailers).nthCalledWith(1, headers);

    //grpcClientRequestOn, data
    expect(mockedWrite).nthCalledWith(1, Buffer.from([123, 456]));

    //grpcClientRequestOn, end
    expect(getTrailersPayload).nthCalledWith(1, headers); //trailingHeaders -> extractTrailingHeaders on response = return headers
    expect(mockedWrite).nthCalledWith(2, Buffer.from(new Uint8Array([123, 456])));
    expect(mockedWrite).nthCalledWith(3, Buffer.from(new Uint8Array([789, 154])));
    expect(mockedEnd).toBeCalledTimes(1);

    //expressReqOn, data
    expect(mockedWriteGRPC).nthCalledWith(1, Buffer.from(['test', 123].toString()));

    //expressReqOn, end
    expect(mockedEndGRPC).toBeCalledTimes(1);
  });

  it('Extract headers', () => {
    const headers: RequestHeaders = {
      [http2.constants.HTTP2_HEADER_STATUS]: 200,
      [http2.constants.HTTP2_HEADER_PATH]: 'mytestpath',
      'content-type': 'application/grpc',
      'trailer': 'meta',
      'date': 'Thu, 26 Aug 2021 10:47:45 GMT',
      'custom-header': 'custom test'
    };
    const middleware = new Middleware({path: 'http://127.0.0.1:8080'});

    expect(middleware.extractHeaders(headers)).toEqual({':path': 'mytestpath', 'custom-header': 'custom test'});
  });

  it('extractTrailingHeaders', () => {
    const headers: RequestHeaders = {
      [http2.constants.HTTP2_HEADER_STATUS]: 200,
      'content-type': 'application/grpc',
      'date': 'Thu, 26 Aug 2021 10:47:45 GMT',
      'grpc-data': 'test',
      'Trailer': 'Content-MD5',
      'Content-MD5': '7895bf4b8828b55ceaf47747b4bca667'
    };
    const middleware = new Middleware({path: 'http://127.0.0.1:8080'});

    expect(middleware.extractTrailingHeaders(headers)).toEqual({'content-md5': '7895bf4b8828b55ceaf47747b4bca667'});
  });

  it('getTrailersPayload', () => {
    const headers: RequestHeaders = {
      'Content-MD5': '7895bf4b8828b55ceaf47747b4bca667',
      'Content-SHA256': '9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08'
    };
    const middleware = new Middleware({path: 'http://127.0.0.1:8080'});


    const trailerBuffer = Buffer.from([
      'Content-MD5: 7895bf4b8828b55ceaf47747b4bca667',
      'Content-SHA256: 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08'
    ].join('\n'));
    const trailerDataHeader = Buffer.from([1 << 7, 0, 0, 0, trailerBuffer.length]);

    expect(middleware.getTrailersPayload(headers)).toEqual([trailerDataHeader, trailerBuffer]);
  });

  it('getTrailersPayload: empty payload', () => {
    const headers: RequestHeaders = {};
    const middleware = new Middleware({path: 'http://127.0.0.1:8080'});

    const trailerBuffer = Buffer.from('');
    const trailerDataHeader = Buffer.from([1 << 7, 0, 0, 0, 0]);

    expect(middleware.getTrailersPayload(headers)).toEqual([trailerDataHeader, trailerBuffer]);
  });
});
