import http2 from 'http2';
import express from 'express';

type MiddlewareOptions = {
  path: string;
  options?: http2.ClientSessionOptions | http2.SecureClientSessionOptions;
};
export type RequestHeaders = Record<string, string | number | string[]>;

export enum RequestType {
  GRPC_TEXT,
  GRPC_PROTO,
  HTTP,
}

const trailerPrefix: string = 'Trailer:';
const skipHeaders: string[] = ['content-type', 'trailer', ':status', 'date'];

export default class Middleware {
  public grpcClient!: http2.ClientHttp2Session;

  constructor(public o: MiddlewareOptions) {
    this.createGrpcClient();
  }

  public createGrpcClient() {
    this.grpcClient = http2.connect(this.o.path, this.o.options);
    this.grpcClient.on('error', (err) => {
      console.log('grpcClient error: ' + JSON.stringify(err))
    });
  }

  public getMiddleware() {
    return (req: express.Request, res: express.Response, next: express.NextFunction) => {
      const requestType = this.getRequestType(req);
      if (requestType === RequestType.HTTP) {
        return next();
      }
      if (this.grpcClient.destroyed) {
        this.createGrpcClient();
      }

      this.callGRPC(requestType, req, res);
    };
  }

  public getRequestType(req: express.Request): RequestType {
    const contentType = req.headers['content-type'];

    if (contentType && contentType.toUpperCase() === 'application/grpc-web+proto'.toUpperCase() && req.method === 'POST') {
      return RequestType.GRPC_PROTO;
    }

    if (contentType && contentType.toUpperCase() === 'application/grpc-web-text'.toUpperCase() && req.method === 'POST') {
      return RequestType.GRPC_TEXT;
    }

    return RequestType.HTTP;
  }

  public callGRPC(type: RequestType.GRPC_TEXT | RequestType.GRPC_PROTO, req: express.Request, res: express.Response) {
    const grpcPath = req.path;

    switch (type) {
      case RequestType.GRPC_PROTO:
        res.setHeader('content-type', 'application/grpc-web+proto');
        break;
      case RequestType.GRPC_TEXT:
        res.setHeader('content-type', 'application/grpc-web-text');
        break;
    }

    const h2req = this.grpcClient.request({
      [http2.constants.HTTP2_HEADER_TE]: 'trailers',
      [http2.constants.HTTP2_HEADER_METHOD]: http2.constants.HTTP2_METHOD_POST,
      [http2.constants.HTTP2_HEADER_CONTENT_TYPE]: 'application/grpc',
      [http2.constants.HTTP2_HEADER_PATH]: grpcPath,
    });

    const caller = this.processUnary(type, req, res, h2req);

    return caller.catch((error) => {
      res.statusCode = 500;
      res.end(JSON.stringify(error));
    });
  }

  public processUnary(type: RequestType, req: express.Request, res: express.Response, h2req: http2.ClientHttp2Stream) {
    return new Promise((resolve, reject) => {
      let trailingHeaders: RequestHeaders = {};

      h2req.on('response', (headers: RequestHeaders) => {
        res.statusCode = headers[http2.constants.HTTP2_HEADER_STATUS] as number;

        trailingHeaders = this.extractTrailingHeaders(headers);
        const extractedHeaders = this.extractHeaders(headers);

        for (const key in extractedHeaders) {
          res.setHeader(key, extractedHeaders[key]);
        }

        if (trailingHeaders) {
          res.addTrailers(trailingHeaders);
        }
      });

      h2req.on('data', (chunk) => {
        switch (type) {
          case RequestType.GRPC_PROTO:
            res.write(Buffer.from(chunk));
            break;
          case RequestType.GRPC_TEXT:
            res.write(Buffer.from(chunk).toString('base64'));
            break;
        }
      });

      h2req.on('end', () => {
        const trailers = this.getTrailersPayload(trailingHeaders);
        if (trailers.length > 0) {
          trailers.forEach((buffer) => res.write(buffer));
        }

        res.end();
        resolve({});
      });

      h2req.on('error', (err) => {
        reject(err);
      });

      // decode and write request data to http2 request
      req.on('data', (chunk: any) => {
        switch (type) {
          case RequestType.GRPC_PROTO:
            h2req.write(Buffer.from(chunk.toString()));
            break;
          case RequestType.GRPC_TEXT:
            h2req.write(Buffer.from(chunk.toString(), 'base64'));
            break;
        }
      });

      req.on('end', () => {
        h2req.end();
      });
    });
  }

  public extractHeaders(headers: RequestHeaders): RequestHeaders {
    const extractedHeaders: RequestHeaders = {};

    for (let headerKey in headers) {
      if (skipHeaders.indexOf(headerKey.toLowerCase()) > -1) {
        continue;
      }

      if (headerKey.startsWith(trailerPrefix)) {
        headerKey = headerKey.substring(0, trailerPrefix.length - 1);
      }

      extractedHeaders[headerKey] = headers[headerKey];
    }

    return extractedHeaders;
  }

  public extractTrailingHeaders(headers: RequestHeaders): RequestHeaders {
    const trailingHeaders: RequestHeaders = {};

    for (let headerKey in headers) {
      if (skipHeaders.indexOf(headerKey.toLowerCase()) > -1 || headerKey.startsWith('grpc-')) {
        continue;
      }

      if (headerKey.startsWith(trailerPrefix)) {
        headerKey = headerKey.substring(0, trailerPrefix.length - 1)
      }

      trailingHeaders[headerKey.toLowerCase()] = headers[headerKey];
    }

    return trailingHeaders;
  }

  public getTrailersPayload(headers: RequestHeaders): Buffer[] {
    const trailerParts = [];

    for (const key in headers) {
      if (Array.isArray(headers[key])) {
        for (const value of headers[key] as string[]) {
          trailerParts.push(`${key}: ${value}`);
        }
      } else {
        trailerParts.push(`${key}: ${headers[key]}`);
      }
    }

    const trailerBuffer = Buffer.from(trailerParts.join('\n'));
    const trailerDataHeader = Buffer.from([1 << 7, 0, 0, 0, trailerBuffer.length]);

    return [
      trailerDataHeader,
      trailerBuffer,
    ];
  }
}
